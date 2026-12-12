package alert

import (
	"context"
	"fmt"
	"time"

	"oci-monitor-anything/internal/protocol"
	"oci-monitor-anything/internal/store"
	"oci-monitor-anything/internal/telegram"
)

type Engine struct {
	store     *store.Store
	tg        *telegram.Client
	tgEnabled bool
}

func NewEngine(st *store.Store, tgClient *telegram.Client, tgEnabled bool) *Engine {
	return &Engine{
		store:     st,
		tg:        tgClient,
		tgEnabled: tgEnabled && tgClient != nil && tgClient.Configured(),
	}
}

func (e *Engine) TelegramConfigured() bool {
	return e.tg != nil && e.tg.Configured()
}

func (e *Engine) TelegramEnabled() bool {
	return e.tgEnabled
}

func (e *Engine) SendTelegramHTML(richHTML string, markup *telegram.InlineKeyboardMarkup) error {
	if !e.TelegramConfigured() {
		return fmt.Errorf("telegram not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err := e.tg.SendRichMessage(ctx, "", richHTML, nil, markup, false); err == nil {
		return nil
	}
	_, err := e.tg.SendMessage(ctx, "", richHTML, markup, false)
	return err
}

func (e *Engine) trigger(ruleKey, severity, nodeID, source, title, detail string) {
	rec, isNew, err := e.store.UpsertAlert(ruleKey, severity, nodeID, source, title, detail)
	if err != nil || rec == nil {
		return
	}
	if isNew && e.tgEnabled && (severity == "critical" || severity == "warning") {
		card := telegram.FormatAlertCard(*rec, "")
		kb := telegram.AlertKeyboard(rec.ID, false)
		if err := e.SendTelegramHTML(card, kb); err == nil {
			_ = e.store.MarkAlertNotified(rec.ID)
		}
	}
}

func (e *Engine) resolve(ruleKey, title, nodeID string) {
	resolved, startedTS, err := e.store.ResolveAlertByRule(ruleKey)
	if err == nil && resolved && e.tgEnabled {
		card := telegram.FormatResolvedCard(title, nodeID, ruleKey, startedTS)
		kb := telegram.AlertKeyboard(0, true)
		_ = e.SendTelegramHTML(card, kb)
	}
}

func (e *Engine) EvaluateTelemetry(nodeID string, m protocol.MetricSample, services []protocol.ServiceInfo) {
	e.resolve("node_offline:"+nodeID, telegram.L("Node offline: ", "Server terputus: ")+nodeID, nodeID)

	if m.RAMPct >= 95 {
		e.trigger("ram_high:"+nodeID, "critical", nodeID, "memory",
			fmt.Sprintf(telegram.L("Critical RAM usage on %s (%.1f%%)", "Penggunaan RAM kritis pada %s (%.1f%%)"), nodeID, m.RAMPct),
			fmt.Sprintf(telegram.L("Memory at %.1f%% (available %.1f GiB)", "Memori terpakai %.1f%% (tersedia %.1f GiB)"), m.RAMPct, float64(m.RAMAvail)/1073741824.0))
	} else if m.RAMPct >= 90 {
		e.trigger("ram_high:"+nodeID, "warning", nodeID, "memory",
			fmt.Sprintf(telegram.L("High RAM usage on %s (%.1f%%)", "Penggunaan RAM tinggi pada %s (%.1f%%)"), nodeID, m.RAMPct),
			fmt.Sprintf(telegram.L("Memory at %.1f%% (available %.1f GiB)", "Memori terpakai %.1f%% (tersedia %.1f GiB)"), m.RAMPct, float64(m.RAMAvail)/1073741824.0))
	} else if m.RAMPct < 85 {
		e.resolve("ram_high:"+nodeID, telegram.L("High RAM usage on ", "Penggunaan RAM tinggi pada ")+nodeID, nodeID)
	}

	if m.DiskUsedPct >= 93 {
		e.trigger("disk_high:"+nodeID, "critical", nodeID, "storage",
			fmt.Sprintf(telegram.L("Critical disk usage on %s (%.1f%%)", "Kapasitas disk kritis pada %s (%.1f%%)"), nodeID, m.DiskUsedPct),
			fmt.Sprintf(telegram.L("Root filesystem / is %.1f%% full", "Kapasitas partisi utama / telah mencapai %.1f%%"), m.DiskUsedPct))
	} else if m.DiskUsedPct >= 85 {
		e.trigger("disk_high:"+nodeID, "warning", nodeID, "storage",
			fmt.Sprintf(telegram.L("High disk usage on %s (%.1f%%)", "Kapasitas disk hampir penuh pada %s (%.1f%%)"), nodeID, m.DiskUsedPct),
			fmt.Sprintf(telegram.L("Root filesystem / is %.1f%% full", "Kapasitas partisi utama / telah mencapai %.1f%%"), m.DiskUsedPct))
	} else if m.DiskUsedPct < 82 {
		e.resolve("disk_high:"+nodeID, telegram.L("High disk usage on ", "Kapasitas disk hampir penuh pada ")+nodeID, nodeID)
	}

	for _, svc := range services {
		key := fmt.Sprintf("svc_down:%s:%s", nodeID, svc.Unit)
		if svc.ActiveState == "failed" || (svc.CanControl && svc.ActiveState != "active" && svc.ActiveState != "activating") {
			e.trigger(key, "critical", nodeID, "systemd",
				fmt.Sprintf(telegram.L("Service stopped: %s on %s", "Layanan berhenti: %s pada %s"), svc.Unit, nodeID),
				fmt.Sprintf(telegram.L("Unit %s state is %s (%s)", "Status unit %s saat ini %s (%s)"), svc.Unit, svc.ActiveState, svc.SubState))
		} else if svc.ActiveState == "active" {
			e.resolve(key, fmt.Sprintf(telegram.L("Service %s on %s", "Layanan %s pada %s"), svc.Unit, nodeID), nodeID)
		}
	}
}

func (e *Engine) EvaluateFinOps(snap protocol.FinOpsSnapshot) {
	nodeID := snap.NodeID
	if snap.Status != "ok" {
		return
	}
	costKey := "oci_cost:" + nodeID
	if snap.CostMTD > 0.009 || snap.CostYesterday > 0.009 {
		e.trigger(costKey, "critical", nodeID, "oci-finops",
			fmt.Sprintf(telegram.L("OCI spend detected on %s (%s %.2f MTD)", "Tagihan OCI terdeteksi pada %s (%s %.2f MTD)"), nodeID, snap.Currency, snap.CostMTD),
			fmt.Sprintf(telegram.L("Yesterday: %s %.2f | MTD: %s %.2f — check Always Free limits immediately.", "Kemarin: %s %.2f | Bulan Berjalan: %s %.2f — segera periksa batas Always Free."), snap.Currency, snap.CostYesterday, snap.Currency, snap.CostMTD))
	} else {
		e.resolve(costKey, telegram.L("OCI spend detected on ", "Tagihan OCI terdeteksi pada ")+nodeID, nodeID)
	}

	idleKey := "oci_idle:" + nodeID
	if snap.IdleCPUP95 != nil && snap.IdleRAMP95 != nil && !snap.IdleSafe {
		e.trigger(idleKey, "warning", nodeID, "oci-finops",
			fmt.Sprintf(telegram.L("OCI Idle Warning (<20%%) on %s", "Peringatan Idle OCI (<20%%) pada %s"), nodeID),
			fmt.Sprintf(telegram.L("7d p95 CPU (%.1f%%) and RAM (%.1f%%) are both below the 20%% threshold", "CPU p95 (%.1f%%) dan RAM p95 (%.1f%%) dalam 7 hari terakhir keduanya di bawah ambang 20%%"), *snap.IdleCPUP95, *snap.IdleRAMP95))
	} else if snap.IdleSafe {
		e.resolve(idleKey, telegram.L("OCI Idle Warning (<20%) on ", "Peringatan Idle OCI (<20%) pada ")+nodeID, nodeID)
	}
}

func (e *Engine) EvaluateProbes(views []protocol.ProbeView) {
	for _, v := range views {
		if v.Latest == nil {
			continue
		}
		downKey := fmt.Sprintf("probe_down:%d", v.ID)
		if !v.Latest.OK {
			consecFail := true
			if len(v.History) >= 2 && v.History[len(v.History)-2].OK {
				consecFail = false
			}
			if consecFail {
				e.trigger(downKey, "critical", v.NodeHint, "prober",
					fmt.Sprintf(telegram.L("Endpoint unreachable: %s", "Endpoint tidak dapat dijangkau: %s"), v.Name),
					fmt.Sprintf(telegram.L("%s failed: %s (TTFB %dms)", "%s gagal diakses: %s (TTFB %dms)"), v.URL, v.Latest.Error, v.Latest.TTFBMs))
			}
		} else {
			e.resolve(downKey, "Endpoint "+v.Name, v.NodeHint)
		}

		sslKey := fmt.Sprintf("ssl_exp:%d", v.ID)
		if v.Latest.SSLDaysLeft != nil {
			days := *v.Latest.SSLDaysLeft
			if days <= 5 {
				e.trigger(sslKey, "critical", v.NodeHint, "tls",
					fmt.Sprintf(telegram.L("TLS certificate expires in %d days: %s", "Sertifikat TLS berakhir dalam %d hari: %s"), days, v.Name),
					fmt.Sprintf(telegram.L("Certificate for %s (issuer: %s) expires in %d days", "Sertifikat %s (penerbit: %s) berakhir dalam %d hari"), v.URL, v.Latest.SSLIssuer, days))
			} else if days <= 14 {
				e.trigger(sslKey, "warning", v.NodeHint, "tls",
					fmt.Sprintf(telegram.L("TLS certificate renewing soon (%d days): %s", "Sertifikat TLS perlu diperbarui (%d hari): %s"), days, v.Name),
					fmt.Sprintf(telegram.L("Certificate for %s (issuer: %s) expires in %d days", "Sertifikat %s (penerbit: %s) berakhir dalam %d hari"), v.URL, v.Latest.SSLIssuer, days))
			} else {
				e.resolve(sslKey, telegram.L("TLS certificate ", "Sertifikat TLS ")+v.Name, v.NodeHint)
			}
		}
	}
}

func (e *Engine) EvaluateOfflineNodes(nodes []store.StoredNode) {
	now := time.Now().Unix()
	for _, n := range nodes {
		if n.LastSeen > 0 && now-n.LastSeen > 60 {
			e.trigger("node_offline:"+n.ID, "critical", n.ID, "heartbeat",
				fmt.Sprintf(telegram.L("Node offline: %s", "Server terputus: %s"), n.ID),
				fmt.Sprintf(telegram.L("No telemetry received from %s for %ds", "Tidak ada telemetri diterima dari %s selama %d detik"), n.ID, now-n.LastSeen))
		}
	}
}
