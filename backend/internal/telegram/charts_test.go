package telegram

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"oci-monitor-anything/internal/protocol"
	"oci-monitor-anything/internal/store"
)

func TestRenderFleetChartPNG(t *testing.T) {
	now := time.Now().Unix()
	mkSeries := func(baseCPU, baseRAM, phase float64) []protocol.MetricSample {
		out := make([]protocol.MetricSample, 60)
		for i := 0; i < 60; i++ {
			ft := float64(i)
			cpu := baseCPU + 2.2*math.Sin(ft*0.24+phase) + 1.1*math.Cos(ft*0.53)
			if i == 42 {
				cpu += 5.4
			}
			ram := baseRAM + 1.4*math.Sin(ft*0.12+phase) + 0.4*math.Cos(ft*0.35)
			out[i] = protocol.MetricSample{
				TS:     now - int64((59-i)*60),
				CPUPct: cpu,
				RAMPct: ram,
			}
		}
		return out
	}

	previewDir := os.Getenv("CHART_PREVIEW_DIR")

	cases := []struct {
		name string
		lang string
		curr string
		n1   string
		r1   string
		n2   string
		r2   string
	}{
		{"en", "en", "USD", "oci-eu-frankfurt", "eu-frankfurt-1", "oci-us-west", "us-phoenix-1"},
		{"id", "id", "SGD", "oci-node-1", "ap-batam-1", "oci-node-2", "ap-singapore-2"},
	}

	for _, tc := range cases {
		Configure(RuntimeConfig{
			AppName:      "OCI-MonitorAnything",
			PortalURL:    "https://monitor.example.com",
			Lang:         tc.lang,
			Location:     time.UTC,
			DailyHour:    8,
			DailyEnabled: true,
		})
		snap := FleetSnapshot{
			TS: now,
			Summary: FleetSummary{
				NodesTotal: 2, NodesOnline: 2, HealthScore: 100, Currency: tc.curr, CostMTDTotal: 0,
			},
			Nodes: []NodeState{
				{Meta: store.StoredNode{ID: tc.n1, Region: tc.r1, CPUCores: 4, RAMTotalBytes: 24 * 1024 * 1024 * 1024, Status: "online"}},
				{Meta: store.StoredNode{ID: tc.n2, Region: tc.r2, CPUCores: 4, RAMTotalBytes: 24 * 1024 * 1024 * 1024, Status: "online"}},
			},
		}
		series := map[string][]protocol.MetricSample{
			tc.n1: mkSeries(22.4, 28.4, 0.2),
			tc.n2: mkSeries(19.6, 21.2, 1.9),
		}
		t0 := time.Now()
		b, err := RenderFleetChartPNG(snap, series, "1h")
		if err != nil {
			t.Fatalf("RenderFleetChartPNG(%s) error: %v", tc.name, err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("decode png (%s): %v", tc.name, err)
		}
		if cfg.Width != chartCanvasW || cfg.Height != chartCanvasH {
			t.Fatalf("unexpected dimensions %dx%d", cfg.Width, cfg.Height)
		}
		t.Logf("rendered %s: %dx%d, %d bytes in %v", tc.name, cfg.Width, cfg.Height, len(b), time.Since(t0))
		if previewDir != "" {
			_ = os.WriteFile(filepath.Join(previewDir, "digest_preview_"+tc.name+".png"), b, 0644)
		}
	}
}
