package oci

import (
	"testing"
	"time"

	"oci-monitor-anything/internal/protocol"
)

func TestResolveAccountTier(t *testing.T) {
	cases := []struct {
		name        string
		manual      string
		limOCPU     int64
		limRAM      int64
		regions     int
		ocpuUsed    float64
		ramUsed     float64
		costMTD     float64
		costYest    float64
		wantTier    string
		wantSource  string
	}{
		{"manual free", "free", 80, 512, 2, 4, 24, 0, 0, "free", "manual"},
		{"manual free_tier alias", "free_tier", 80, 512, 2, 4, 24, 0, 0, "free", "manual"},
		{"manual auto falls through", "auto", 0, 0, 1, 2, 12, 0, 0, "free", "auto-default"},
		{"manual payg", "payg", 2, 12, 1, 2, 12, 0, 0, "payg", "manual"},
		{"limits api free", "", 2, 12, 1, 2, 12, 0, 0, "free", "limits-api"},
		{"limits api payg", "", 80, 512, 1, 1, 6, 0, 0, "payg", "limits-api"},
		{"limits api ram free", "", 0, 12, 1, 1, 6, 0, 0, "free", "limits-api"},
		{"auto capacity payg 4/24", "", 0, 0, 1, 4, 24, 0, 0, "payg", "auto-capacity"},
		{"auto capacity payg 3/18", "", 0, 0, 1, 3, 18, 0, 0, "payg", "auto-capacity"},
		{"auto regions payg", "", 0, 0, 2, 2, 12, 0, 0, "payg", "auto-regions"},
		{"auto spend payg", "", 0, 0, 1, 2, 12, 0.50, 0, "payg", "auto-spend"},
		{"auto default free 2/12", "", 0, 0, 1, 2, 12, 0, 0, "free", "auto-default"},
		{"auto default free 1/6", "", 0, 0, 1, 1, 6, 0, 0, "free", "auto-default"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotTier, gotSrc := resolveAccountTier(tc.manual, tc.limOCPU, tc.limRAM, tc.regions, tc.ocpuUsed, tc.ramUsed, tc.costMTD, tc.costYest)
			if gotTier != tc.wantTier || gotSrc != tc.wantSource {
				t.Fatalf("got (%s, %s), want (%s, %s)", gotTier, gotSrc, tc.wantTier, tc.wantSource)
			}
		})
	}
}

func TestApplyAccountTierRecalculatesA1Hours(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	sec := BuildA1HoursSection(1000, 6000, 3000, 18000, now)
	snap := protocol.FinOpsSnapshot{
		NodeID:     "test-node",
		Account:    "payg",
		OCPULimit:  4,
		RAMGBLimit: 24,
		Sections:   []protocol.FinOpsSection{*sec},
	}

	// Switch to Free Tier (2/12 · 1,500/9,000h) — projected ~2,137 / ~12,827 should become "warn"
	ApplyAccountTier(&snap, "free", "manual")
	if snap.Account != "free" || snap.OCPULimit != 2 || snap.RAMGBLimit != 12 {
		t.Fatalf("unexpected limits after free override: %+v", snap)
	}
	if snap.Sections[0].Rows[0].Cells[3] != "1,500" || snap.Sections[0].Rows[0].Status != "warn" {
		t.Fatalf("expected OCPU-h limit 1,500 + warn, got %+v", snap.Sections[0].Rows[0])
	}
	if snap.Sections[0].Rows[1].Cells[3] != "9,000" || snap.Sections[0].Rows[1].Status != "warn" {
		t.Fatalf("expected GB-h limit 9,000 + warn, got %+v", snap.Sections[0].Rows[1])
	}

	// Switch back to PAYG (4/24 · 3,000/18,000h) — should become "ok"
	ApplyAccountTier(&snap, "payg", "manual")
	if snap.Account != "payg" || snap.OCPULimit != 4 || snap.RAMGBLimit != 24 {
		t.Fatalf("unexpected limits after payg override: %+v", snap)
	}
	if snap.Sections[0].Rows[0].Cells[3] != "3,000" || snap.Sections[0].Rows[0].Status != "ok" {
		t.Fatalf("expected OCPU-h limit 3,000 + ok, got %+v", snap.Sections[0].Rows[0])
	}
}
