package telegram

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"oci-monitor-anything/internal/protocol"
)

var (
	colCanvas    = color.RGBA{7, 9, 19, 255}      // #070913
	colCard      = color.RGBA{14, 18, 34, 255}    // #0e1222
	colElevated  = color.RGBA{20, 26, 46, 255}    // #141a2e
	colBorder    = color.RGBA{36, 46, 72, 255}    // subtle crisp hairline
	colGrid      = color.RGBA{30, 39, 62, 255}    // dashed chart grid
	colTextPri   = color.RGBA{248, 250, 252, 255} // #f8fafc
	colTextSec   = color.RGBA{148, 163, 184, 255} // #94a3b8
	colTextMuted = color.RGBA{100, 116, 139, 255} // #64748b

	colCyan    = color.RGBA{6, 182, 212, 255}   // #06b6d4
	colViolet  = color.RGBA{168, 85, 247, 255}  // #a855f7
	colEmerald = color.RGBA{16, 185, 129, 255}  // #10b981
	colSky     = color.RGBA{56, 189, 248, 255}  // #38bdf8
	colAmber   = color.RGBA{245, 158, 11, 255}  // #f59e0b
	colRose    = color.RGBA{244, 63, 94, 255}   // #f43f5e
	colTrack   = color.RGBA{30, 41, 59, 255}    // meter track
)

type fontBank struct {
	sansReg  *opentype.Font
	sansBold *opentype.Font
	monoReg  *opentype.Font
	monoBold *opentype.Font
	faces    map[string]font.Face
	mu       sync.Mutex
}

var (
	fontsOnce      sync.Once
	fonts          *fontBank
	fontsErr       error
	baseCanvasOnce sync.Once
	baseCanvas     *image.RGBA
)

func getBaseCanvas(fb *fontBank) *image.RGBA {
	baseCanvasOnce.Do(func() {
		const W, H = 1200, 760
		img := image.NewRGBA(image.Rect(0, 0, W, H))
		draw.Draw(img, img.Bounds(), &image.Uniform{colCanvas}, image.Point{}, draw.Src)
		drawRadialGlow(img, 240, 0, 420, 200, colViolet, 0.13)
		drawRadialGlow(img, 980, 0, 420, 200, colCyan, 0.10)

		// Static top brand mark only (subtitle & footer drawn dynamically per config/language)
		drawGradientRoundedRect(img, 28, 20, 42, 42, 11, colViolet, colCyan)
		drawTextCenter(img, fb.face("sb", 22), "O", 28+21, 49, colTextPri)

		// Static 4 KPI cards + 2 chart cards + 2 bottom cards
		kpiY, kpiH, kpiW, gap := 80, 82, 274, 16
		for i := 0; i < 4; i++ {
			drawCard(img, 28+i*(kpiW+gap), kpiY, kpiW, kpiH, 14)
		}
		colW := 564
		drawCard(img, 28, 178, colW, 266, 14)
		drawCard(img, 28+colW+gap, 178, colW, 266, 14)
		drawCard(img, 28, 460, colW, 258, 14)
		drawCard(img, 28+colW+gap, 460, colW, 258, 14)

		baseCanvas = img
	})
	return baseCanvas
}

func loadFontFile(paths ...string) (*opentype.Font, error) {
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil {
			return opentype.Parse(b)
		}
	}
	return nil, fmt.Errorf("font not found: %v", paths)
}

func getFonts() (*fontBank, error) {
	fontsOnce.Do(func() {
		sr, err := loadFontFile("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", "/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf")
		if err != nil {
			fontsErr = err
			return
		}
		sb, err := loadFontFile("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf")
		if err != nil {
			sb = sr
		}
		mr, err := loadFontFile("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf", "/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf")
		if err != nil {
			mr = sr
		}
		mb, err := loadFontFile("/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf")
		if err != nil {
			mb = mr
		}
		fonts = &fontBank{
			sansReg:  sr,
			sansBold: sb,
			monoReg:  mr,
			monoBold: mb,
			faces:    make(map[string]font.Face),
		}
	})
	return fonts, fontsErr
}

func (fb *fontBank) face(kind string, size float64) font.Face {
	key := fmt.Sprintf("%s:%.1f", kind, size)
	fb.mu.Lock()
	defer fb.mu.Unlock()
	if f, ok := fb.faces[key]; ok {
		return f
	}
	src := fb.sansReg
	switch kind {
	case "sb":
		src = fb.sansBold
	case "mr":
		src = fb.monoReg
	case "mb":
		src = fb.monoBold
	}
	f, err := opentype.NewFace(src, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil
	}
	fb.faces[key] = f
	return f
}

// RenderFleetChartPNG generates a crisp 1200x760 Aurora Enterprise telemetry dashboard PNG.
func RenderFleetChartPNG(snap FleetSnapshot, seriesMap map[string][]protocol.MetricSample, rangeLabel string) ([]byte, error) {
	fb, err := getFonts()
	if err != nil {
		return nil, err
	}

	const W, H = 1200, 760
	bgCanvas := getBaseCanvas(fb)
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	copy(img.Pix, bgCanvas.Pix)

	cfg := GetConfig()
	drawText(img, fb.face("sb", 21), cfg.AppName, 84, 41, colTextPri)
	drawText(img, fb.face("mr", 11.5), L("ORACLE CLOUD CONTROL PLANE  ·  FLEET TELEMETRY", "PANEL KONTROL ORACLE CLOUD  ·  TELEMETRI ARMADA"), 84, 59, colCyan)

	// Dynamic footer (zero hardcoded domains/regions/bot handles)
	footLeft := L("Always Free $0/mo Guard Active", "Pengaman Always Free $0/bln Aktif")
	if cfg.PortalURL != "" {
		footLeft = cfg.PortalURL + "  ·  " + footLeft
	}
	drawText(img, fb.face("mr", 10.5), footLeft, 28, H-16, colTextMuted)
	regionSummary := buildRegionSummary(snap.Nodes)
	footRight := regionSummary
	if cfg.BotUsername != "" {
		if footRight != "" {
			footRight += "  ·  @" + cfg.BotUsername
		} else {
			footRight = "@" + cfg.BotUsername
		}
	}
	if footRight != "" {
		drawTextRight(img, fb.face("mr", 10.5), footRight, W-28, H-16, colTextMuted)
	}

	// Right badges: Timeframe + Score + Timestamp
	nowStr := FormatDateTime(NowLocal(), " · ")
	drawTextRight(img, fb.face("mr", 11.5), nowStr, W-28, 59, colTextMuted)

	score := snap.Summary.HealthScore
	scoreCol := colEmerald
	if score < 70 {
		scoreCol = colRose
	} else if score < 90 {
		scoreCol = colAmber
	}
	scoreTxt := fmt.Sprintf("%s %d/100", L("SCORE", "SKOR"), score)
	drawPill(img, fb.face("mb", 11.5), scoreTxt, W-28-126, 22, 126, 24, blendColor(colCard, scoreCol, 0.18), scoreCol, scoreCol)

	rngTxt := L("RANGE ", "RENTANG ") + strings.ToUpper(RangeLabel(rangeLabel))
	drawPill(img, fb.face("mb", 11), rngTxt, W-28-126-10-142, 22, 142, 24, colElevated, colBorder, colCyan)

	// 2. Top 4 KPI Cards (y=80..162)
	kpiY, kpiW, gap := 80, 274, 16
	totalCores := 0
	var totalRAM uint64
	for _, n := range snap.Nodes {
		totalCores += n.Meta.CPUCores
		totalRAM += n.Meta.RAMTotalBytes
	}

	minSSL := -1
	var avgTTFB float64
	ttfbCnt := 0
	for _, p := range snap.Probes {
		if p.Latest != nil {
			if p.Latest.SSLDaysLeft != nil && (minSSL < 0 || *p.Latest.SSLDaysLeft < minSSL) {
				minSSL = *p.Latest.SSLDaysLeft
			}
			avgTTFB += float64(p.Latest.TTFBMs)
			ttfbCnt++
		}
	}
	if ttfbCnt > 0 {
		avgTTFB /= float64(ttfbCnt)
	}

	// KPI 1: Fleet Status
	x0 := 28
	drawText(img, fb.face("mr", 10.5), L("FLEET STATUS", "STATUS ARMADA"), x0+16, kpiY+22, colTextMuted)
	fleetCol := colEmerald
	if snap.Summary.NodesOnline < snap.Summary.NodesTotal {
		fleetCol = colAmber
	}
	drawText(img, fb.face("mb", 21), fmt.Sprintf("%d/%d %s", snap.Summary.NodesOnline, snap.Summary.NodesTotal, L("ONLINE", "AKTIF")), x0+16, kpiY+50, fleetCol)
	drawText(img, fb.face("mr", 11), fmt.Sprintf("%d OCPU · %.0f GiB RAM", totalCores, float64(totalRAM)/(1024*1024*1024)), x0+16, kpiY+70, colTextSec)

	// KPI 2: OCI Spend
	x1 := x0 + kpiW + gap
	drawText(img, fb.face("mr", 10.5), L("OCI SPEND (MTD)", "BIAYA OCI (MTD)"), x1+16, kpiY+22, colTextMuted)
	costCol := colEmerald
	if snap.Summary.CostMTDTotal > 0.009 {
		costCol = colRose
	}
	curr := snap.Summary.Currency
	if curr == "" {
		curr = "USD"
	}
	costSub := L("Always Free · $0/mo", "Always Free · $0/bulan")
	if snap.Summary.CostMTDTotal > 0.009 {
		costSub = L("Billed usage detected!", "Tagihan terdeteksi!")
	}
	drawText(img, fb.face("mb", 21), fmt.Sprintf("%s %.2f", curr, snap.Summary.CostMTDTotal), x1+16, kpiY+50, costCol)
	drawText(img, fb.face("mr", 11), costSub, x1+16, kpiY+70, colTextSec)

	// KPI 3: Endpoints & TLS
	x2 := x1 + kpiW + gap
	drawText(img, fb.face("mr", 10.5), L("ENDPOINTS & TLS", "ENDPOINT & TLS"), x2+16, kpiY+22, colTextMuted)
	probeCol := colCyan
	if snap.Summary.ProbesHealthy < snap.Summary.ProbesTotal {
		probeCol = colAmber
	}
	probeVal := fmt.Sprintf("%d/%d %s", snap.Summary.ProbesHealthy, snap.Summary.ProbesTotal, L("HEALTHY", "NORMAL"))
	if snap.Summary.ProbesTotal == 0 {
		probeVal = L("NO PROBES", "BELUM ADA")
		probeCol = colTextMuted
	}
	drawText(img, fb.face("mb", 21), probeVal, x2+16, kpiY+50, probeCol)
	sslSub := fmt.Sprintf("%s %.0fms TTFB", L("Avg", "Rerata"), avgTTFB)
	if minSSL >= 0 {
		sslSub = fmt.Sprintf("SSL min %d%s · %s %.0fms", minSSL, L("d", " hr"), L("Avg", "Rerata"), avgTTFB)
	} else if snap.Summary.ProbesTotal == 0 {
		sslSub = L("Add probes in Web UI", "Tambah endpoint di Web UI")
	}
	drawText(img, fb.face("mr", 11), sslSub, x2+16, kpiY+70, colTextSec)

	// KPI 4: Dynamic Peer Link (Multi-Node) OR Edge Latency (Single-Node)
	x3 := x2 + kpiW + gap
	if len(snap.Interconnect.Peers) > 0 {
		p0 := snap.Interconnect.Peers[0]
		hubCity := strings.ToUpper(shortCity(snap.Interconnect.HubRegion))
		peerCity := strings.ToUpper(shortCity(p0.Region))
		if hubCity == "" {
			hubCity = "HUB"
		}
		if peerCity == "" {
			peerCity = strings.ToUpper(truncateStr(p0.NodeID, 10))
		}
		drawText(img, fb.face("mr", 10.5), truncateStr(hubCity+" ⇄ "+peerCity, 24), x3+16, kpiY+22, colTextMuted)
		rttMain := L("MEASURING", "MENGUKUR")
		rttCol := colAmber
		if p0.Reachable {
			rttMain = fmt.Sprintf("%.1f ms RTT", p0.RTTMs)
			rttCol = colViolet
		}
		drawText(img, fb.face("mb", 21), rttMain, x3+16, kpiY+50, rttCol)
		drawText(img, fb.face("mr", 11), fmt.Sprintf("CF %.1fms · OCI API %.1fms", snap.Interconnect.CloudflareMs, snap.Interconnect.OCIAPIMs), x3+16, kpiY+70, colTextSec)
	} else {
		drawText(img, fb.face("mr", 10.5), L("EDGE & OCI LATENCY", "LATENSI EDGE & OCI"), x3+16, kpiY+22, colTextMuted)
		rttMain := L("MEASURING", "MENGUKUR")
		rttCol := colAmber
		if snap.Interconnect.CloudflareMs > 0 {
			rttMain = fmt.Sprintf("%.1f ms CF", snap.Interconnect.CloudflareMs)
			rttCol = colViolet
		}
		drawText(img, fb.face("mb", 21), rttMain, x3+16, kpiY+50, rttCol)
		drawText(img, fb.face("mr", 11), fmt.Sprintf("OCI API %.1fms · %s", snap.Interconnect.OCIAPIMs, L("Single Node", "1 Server")), x3+16, kpiY+70, colTextSec)
	}

	// Prepare aligned series dynamically for 1..4 nodes
	nodeIDs := make([]string, 0, len(snap.Nodes))
	for i, n := range snap.Nodes {
		if i >= 4 {
			break
		}
		nodeIDs = append(nodeIDs, n.Meta.ID)
	}
	var base []protocol.MetricSample
	for _, id := range nodeIDs {
		if len(seriesMap[id]) > len(base) {
			base = seriesMap[id]
		}
	}
	baseTS := make([]int64, len(base))
	for i, pt := range base {
		baseTS[i] = pt.TS
	}

	cpuColors := []color.RGBA{colCyan, colViolet, colEmerald, colAmber}
	ramColors := []color.RGBA{colEmerald, colSky, colViolet, colAmber}
	cpuSeries := make([]chartSeries, 0, len(nodeIDs))
	ramSeries := make([]chartSeries, 0, len(nodeIDs))
	for i, id := range nodeIDs {
		ser := seriesMap[id]
		cpuSeries = append(cpuSeries, chartSeries{
			Label:  id,
			Color:  cpuColors[i%len(cpuColors)],
			Values: alignSeries(baseTS, ser, func(m protocol.MetricSample) float64 { return m.CPUPct }),
		})
		ramSeries = append(ramSeries, chartSeries{
			Label:  id,
			Color:  ramColors[i%len(ramColors)],
			Values: alignSeries(baseTS, ser, func(m protocol.MetricSample) float64 { return m.RAMPct }),
		})
	}

	// 3. Row 1 Time-Series Charts (y=178..444, h=266, w=564)
	row1Y, row1H, colW := 178, 266, 564
	cpuTitle := L("CPU Usage", "Penggunaan CPU")
	ramTitle := L("Memory Usage", "Penggunaan Memori")
	drawMultiLineChartCard(img, fb, 28, row1Y, colW, row1H, cpuTitle, baseTS, cpuSeries, 100, "%")
	drawMultiLineChartCard(img, fb, 28+colW+gap, row1Y, colW, row1H, ramTitle, baseTS, ramSeries, 100, "%")

	// 4. Row 2: Capacity & Idle Guard (Left) + Edge Latency & SSL (Right) (y=460..718, h=258)
	row2Y, row2H := 460, 258
	drawCapacityCard(img, fb, 28, row2Y, colW, row2H, snap.Nodes)
	drawEndpointsCard(img, fb, 28+colW+gap, row2Y, colW, row2H, snap.Probes)

	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

type chartSeries struct {
	Label  string
	Color  color.RGBA
	Values []float64
}

func alignSeries(baseTS []int64, src []protocol.MetricSample, pick func(protocol.MetricSample) float64) []float64 {
	out := make([]float64, len(baseTS))
	if len(src) == 0 {
		return out
	}
	j := 0
	for i, t := range baseTS {
		for j+1 < len(src) && abs64(src[j+1].TS-t) <= abs64(src[j].TS-t) {
			j++
		}
		out[i] = pick(src[j])
	}
	return out
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func seriesStats(vals []float64) (now, avg, peak float64) {
	if len(vals) == 0 {
		return 0, 0, 0
	}
	now = vals[len(vals)-1]
	peak = vals[0]
	var sum float64
	for _, v := range vals {
		sum += v
		if v > peak {
			peak = v
		}
	}
	avg = sum / float64(len(vals))
	return now, avg, peak
}

func drawMultiLineChartCard(
	img *image.RGBA,
	fb *fontBank,
	x, y, w, h int,
	title string,
	ts []int64,
	series []chartSeries,
	maxY float64,
	unit string,
) {
	drawText(img, fb.face("sb", 14), title, x+18, y+27, colTextPri)

	// Top-right legend (right to left)
	rightCursor := x + w - 18
	for i := len(series) - 1; i >= 0; i-- {
		s := series[i]
		nowV, _, _ := seriesStats(s.Values)
		leg := fmt.Sprintf("%s %.1f%s", truncateStr(s.Label, 14), nowV, unit)
		drawTextRight(img, fb.face("mb", 11), leg, rightCursor, y+26, colTextPri)
		lw := measureText(fb.face("mb", 11), leg)
		drawFilledCircle(img, float32(rightCursor-lw-10), float32(y+22), 4, s.Color)
		rightCursor = rightCursor - lw - 24
	}

	// Plot bounds
	px := x + 48
	py := y + 46
	pw := w - 66
	ph := h - 102

	// Horizontal dashed grid + Y labels
	for step := 0; step <= 4; step++ {
		frac := float64(step) / 4.0
		gy := py + int(math.Round(float64(ph)*(1.0-frac)))
		if step == 0 {
			drawHLine(img, px, px+pw, gy, colBorder)
		} else {
			drawDashedHLine(img, px, px+pw, gy, colGrid, 4, 4)
		}
		lbl := fmt.Sprintf("%.0f", maxY*frac)
		drawTextRight(img, fb.face("mr", 10), lbl, px-8, gy+3, colTextMuted)
	}

	loc := GetConfig().Location
	if len(ts) >= 2 && len(series) > 0 {
		for i := len(series) - 1; i >= 0; i-- {
			alpha := 0.14
			if i == 0 {
				alpha = 0.18
			}
			drawAreaAndLine(img, px, py, pw, ph, series[i].Values, maxY, series[i].Color, alpha)
		}

		// X-axis local timestamps (4 ticks)
		ticks := []int{0, len(ts) / 3, (len(ts) * 2) / 3, len(ts) - 1}
		for idx, ti := range ticks {
			tx := px + int(math.Round(float64(ti)/float64(len(ts)-1)*float64(pw)))
			lbl := time.Unix(ts[ti], 0).In(loc).Format("15:04")
			if idx == 0 {
				drawText(img, fb.face("mr", 10), lbl, tx, py+ph+16, colTextMuted)
			} else if idx == len(ticks)-1 {
				drawTextRight(img, fb.face("mr", 10), lbl, tx, py+ph+16, colTextMuted)
			} else {
				drawTextCenter(img, fb.face("mr", 10), lbl, tx, py+ph+16, colTextMuted)
			}
		}
	} else {
		drawTextCenter(img, fb.face("mr", 11.5), L("Collecting telemetry samples...", "Mengumpulkan sampel telemetri..."), px+pw/2, py+ph/2, colTextMuted)
	}

	// Bottom divider + stats footer
	footY := y + h - 28
	drawHLine(img, x+16, x+w-16, footY-12, colGrid)
	parts := make([]string, 0, 2)
	for i := 0; i < len(series) && i < 2; i++ {
		_, avg, peak := seriesStats(series[i].Values)
		parts = append(parts, fmt.Sprintf("%s %s %.1f%s (%s %.1f%s)",
			truncateStr(series[i].Label, 14), L("avg", "rerata"), avg, unit, L("peak", "puncak"), peak, unit))
	}
	drawText(img, fb.face("mr", 10), strings.Join(parts, "  ·  "), x+18, footY+6, colTextMuted)
}

func drawCapacityCard(img *image.RGBA, fb *fontBank, x, y, w, h int, nodes []NodeState) {
	drawText(img, fb.face("sb", 14), L("Capacity & OCI Idle Guard", "Kapasitas & Pengaman Idle"), x+18, y+27, colTextPri)
	drawTextRight(img, fb.face("mr", 10.5), L("OCI idle limit = 20%", "Batas idle OCI = 20%"), x+w-18, y+26, colTextMuted)

	if len(nodes) == 0 {
		return
	}
	count := len(nodes)
	if count > 2 {
		count = 2
	}
	subGap := 14
	subW := w - 36
	if count == 2 {
		subW = (w - 36 - subGap) / 2
	}
	subY := y + 44
	subH := h - 60

	for i := 0; i < count; i++ {
		n := nodes[i]
		sx := x + 18 + i*(subW+subGap)
		drawRoundedBox(img, sx, subY, subW, subH, 11, colElevated, colBorder)

		dotCol := colEmerald
		if n.Meta.Status != "online" {
			dotCol = colRose
		}
		drawFilledCircle(img, float32(sx+16), float32(subY+20), 4, dotCol)
		drawText(img, fb.face("mb", 13), truncateStr(n.Meta.ID, 18), sx+26, subY+24, colTextPri)
		drawTextRight(img, fb.face("mr", 10), shortCity(n.Meta.Region), sx+subW-14, subY+24, colTextMuted)

		var cpu, ram, disk float64
		if n.Live != nil && n.Live.Metric != nil {
			cpu = n.Live.Metric.CPUPct
			ram = n.Live.Metric.RAMPct
			disk = n.Live.Metric.DiskUsedPct
		}
		idleVal := 0.0
		idleLbl := "—"
		idleCol := colTextMuted
		if n.FinOps != nil && n.FinOps.IdleCPUP95 != nil && n.FinOps.IdleRAMP95 != nil {
			idleVal = math.Min(*n.FinOps.IdleCPUP95, *n.FinOps.IdleRAMP95)
			idleLbl = fmt.Sprintf("%.0f%% / %.0f%%", *n.FinOps.IdleCPUP95, *n.FinOps.IdleRAMP95)
			if n.FinOps.IdleSafe {
				idleCol = colEmerald
			} else {
				idleCol = colAmber
			}
		}

		barX, barW := sx+14, subW-28
		drawMetricBarRow(img, fb, barX, subY+48, barW, "CPU", fmt.Sprintf("%.1f%%", cpu), cpu, colCyan, -1)
		drawMetricBarRow(img, fb, barX, subY+88, barW, "RAM", fmt.Sprintf("%.1f%%", ram), ram, colViolet, -1)
		drawMetricBarRow(img, fb, barX, subY+128, barW, "Disk", fmt.Sprintf("%.1f%%", disk), disk, colEmerald, -1)
		drawMetricBarRow(img, fb, barX, subY+168, barW, L("Idle 7d p95", "Idle 7h p95"), idleLbl, idleVal, idleCol, 20)
	}
}

func drawMetricBarRow(img *image.RGBA, fb *fontBank, x, y, w int, label, valText string, pct float64, fill color.RGBA, thresholdPct float64) {
	drawText(img, fb.face("mr", 10.5), label, x, y, colTextSec)
	drawTextRight(img, fb.face("mb", 10.5), valText, x+w, y, colTextPri)
	by := y + 8
	drawRoundedBox(img, x, by, w, 7, 3, colTrack, colTrack)
	clamped := math.Max(0, math.Min(100, pct))
	fw := int(math.Round(float64(w) * clamped / 100.0))
	if fw >= 4 {
		drawRoundedBox(img, x, by, fw, 7, 3, fill, fill)
	}
	if thresholdPct > 0 {
		tx := x + int(math.Round(float64(w)*thresholdPct/100.0))
		drawRect(img, tx, by-1, 2, 9, colRose)
	}
}

func drawEndpointsCard(img *image.RGBA, fb *fontBank, x, y, w, h int, probes []protocol.ProbeView) {
	drawText(img, fb.face("sb", 14), L("Endpoints & TLS Health", "Kesehatan Endpoint & Sertifikat TLS"), x+18, y+27, colTextPri)
	drawTextRight(img, fb.face("mr", 10.5), fmt.Sprintf("%d %s", len(probes), L("monitored", "dipantau")), x+w-18, y+26, colTextMuted)

	if len(probes) == 0 {
		drawTextCenter(img, fb.face("mr", 11.5), L("No HTTPS endpoints configured yet", "Belum ada endpoint HTTPS yang dipantau"), x+w/2, y+h/2, colTextMuted)
		return
	}

	sorted := make([]protocol.ProbeView, len(probes))
	copy(sorted, probes)
	sort.Slice(sorted, func(i, j int) bool {
		a, b := int64(99999), int64(99999)
		if sorted[i].Latest != nil {
			a = sorted[i].Latest.TTFBMs
		}
		if sorted[j].Latest != nil {
			b = sorted[j].Latest.TTFBMs
		}
		return a < b
	})

	maxMs := 120.0
	for _, p := range sorted {
		if p.Latest != nil && float64(p.Latest.TTFBMs) > maxMs {
			maxMs = float64(p.Latest.TTFBMs)
		}
	}

	limit := 6
	if len(sorted) < limit {
		limit = len(sorted)
	}
	rowH := 32
	startY := y + 54
	for i := 0; i < limit; i++ {
		p := sorted[i]
		ry := startY + i*rowH
		ok := p.Latest != nil && p.Latest.OK
		dotCol := colEmerald
		if !ok {
			dotCol = colRose
		}
		drawFilledCircle(img, float32(x+22), float32(ry-4), 3.5, dotCol)
		name := truncateStr(p.Name, 20)
		drawText(img, fb.face("sb", 11.5), name, x+34, ry, colTextPri)

		// Bar in the middle
		bx := x + 215
		bw := w - 215 - 132
		var ms int64
		if p.Latest != nil {
			ms = p.Latest.TTFBMs
		}
		barPct := math.Max(6, math.Min(100, float64(ms)/maxMs*100.0))
		drawRoundedBox(img, bx, ry-8, bw, 7, 3, colTrack, colTrack)
		barCol := colCyan
		if !ok {
			barCol = colRose
		} else if ms > 220 {
			barCol = colAmber
		}
		drawRoundedBox(img, bx, ry-8, int(math.Round(float64(bw)*barPct/100.0)), 7, 3, barCol, barCol)

		// Right metrics: TTFB + SSL days
		drawTextRight(img, fb.face("mb", 11), fmt.Sprintf("%dms", ms), x+w-72, ry, colCyan)
		sslStr := "TLS"
		sslCol := colTextMuted
		if p.Latest != nil && p.Latest.SSLDaysLeft != nil {
			sslStr = fmt.Sprintf("%d%s", *p.Latest.SSLDaysLeft, L("d", " hr"))
			if *p.Latest.SSLDaysLeft <= 14 {
				sslCol = colAmber
			} else {
				sslCol = colEmerald
			}
		}
		drawTextRight(img, fb.face("mr", 11), sslStr, x+w-18, ry, sslCol)
	}
	if len(sorted) > limit {
		drawText(img, fb.face("mr", 10), fmt.Sprintf(L("+ %d more endpoints monitored · Open Overview -> Endpoints", "+ %d endpoint lainnya dipantau · Buka Panel Utama -> Endpoint"), len(sorted)-limit), x+18, y+h-14, colTextMuted)
	}
}

/* ===========================
   Low-level Anti-Aliased Vector & Drawing Primitives
   =========================== */

func drawAreaAndLine(img *image.RGBA, px, py, pw, ph int, vals []float64, maxY float64, col color.RGBA, fillAlpha float64) {
	n := len(vals)
	if n < 2 {
		return
	}
	pts := make([]struct{ x, y float32 }, n)
	for i, v := range vals {
		clamped := math.Max(0, math.Min(maxY, v))
		pts[i].x = float32(px) + float32(i)/float32(n-1)*float32(pw)
		pts[i].y = float32(py+ph) - float32(clamped/maxY)*float32(ph)
	}

	// Translucent Area Fill using vector.Rasterizer
	ras := vector.NewRasterizer(img.Bounds().Dx(), img.Bounds().Dy())
	ras.MoveTo(pts[0].x, float32(py+ph))
	for _, p := range pts {
		ras.LineTo(p.x, p.y)
	}
	ras.LineTo(pts[n-1].x, float32(py+ph))
	ras.ClosePath()
	fillCol := color.NRGBA{col.R, col.G, col.B, uint8(math.Round(fillAlpha * 255))}
	ras.Draw(img, img.Bounds(), &image.Uniform{fillCol}, image.Point{})

	// Smooth Anti-Aliased Stroke (2.4px thick via quad segments)
	strokeRas := vector.NewRasterizer(img.Bounds().Dx(), img.Bounds().Dy())
	half := float32(1.25)
	for i := 0; i < n-1; i++ {
		x0, y0 := pts[i].x, pts[i].y
		x1, y1 := pts[i+1].x, pts[i+1].y
		dx, dy := x1-x0, y1-y0
		l := float32(math.Hypot(float64(dx), float64(dy)))
		if l < 0.01 {
			continue
		}
		nx, ny := -dy/l*half, dx/l*half
		strokeRas.MoveTo(x0+nx, y0+ny)
		strokeRas.LineTo(x1+nx, y1+ny)
		strokeRas.LineTo(x1-nx, y1-ny)
		strokeRas.LineTo(x0-nx, y0-ny)
		strokeRas.ClosePath()
	}
	strokeRas.Draw(img, img.Bounds(), &image.Uniform{col}, image.Point{})

	// Crisp endpoint dot
	last := pts[n-1]
	drawFilledCircle(img, last.x, last.y, 4.2, colCard)
	drawFilledCircle(img, last.x, last.y, 3.0, col)
}

func drawCard(img *image.RGBA, x, y, w, h, r int) {
	drawRoundedBox(img, x, y, w, h, r, colCard, colBorder)
}

func drawRoundedBox(img *image.RGBA, x, y, w, h, r int, fill, border color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	if r*2 > w {
		r = w / 2
	}
	if r*2 > h {
		r = h / 2
	}
	// Fast interior fills using draw.Draw (zero per-pixel Hypot on interior!)
	if w > 2*r {
		draw.Draw(img, image.Rect(x+r, y+1, x+w-r, y+h-1), &image.Uniform{fill}, image.Point{}, draw.Src)
		drawHLine(img, x+r, x+w-r-1, y, border)
		drawHLine(img, x+r, x+w-r-1, y+h-1, border)
	}
	if h > 2*r {
		draw.Draw(img, image.Rect(x+1, y+r, x+w-1, y+h-r), &image.Uniform{fill}, image.Point{}, draw.Src)
		drawRect(img, x, y+r, 1, h-2*r, border)
		drawRect(img, x+w-1, y+r, 1, h-2*r, border)
	}
	if r <= 0 {
		return
	}
	// Anti-alias ONLY the 4 r x r corner squares!
	rf := float64(r)
	corners := [4]struct{ x0, y0, cx, cy int }{
		{x, y, x + r, y + r},
		{x + w - r, y, x + w - r - 1, y + r},
		{x, y + h - r, x + r, y + h - r - 1},
		{x + w - r, y + h - r, x + w - r - 1, y + h - r - 1},
	}
	for _, co := range corners {
		for py := co.y0; py < co.y0+r; py++ {
			dy := math.Abs(float64(py-co.cy)) + 0.5
			if py < co.cy {
				dy = float64(co.cy-py) - 0.5
			} else {
				dy = float64(py-co.cy) - 0.5
			}
			for px := co.x0; px < co.x0+r; px++ {
				var dx float64
				if px < co.cx {
					dx = float64(co.cx-px) - 0.5
				} else {
					dx = float64(px-co.cx) - 0.5
				}
				dist := math.Hypot(dx, dy)
				if dist > rf+0.5 {
					continue
				}
				c := fill
				if dist >= rf-1.1 {
					c = border
				}
				if dist > rf-0.5 {
					alpha := math.Max(0, math.Min(1, rf+0.5-dist))
					blendPixel(img, px, py, c, alpha)
				} else {
					img.SetRGBA(px, py, c)
				}
			}
		}
	}
}

func drawGradientRoundedRect(img *image.RGBA, x, y, w, h, r int, from, to color.RGBA) {
	rf := float64(r)
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			dx, dy := 0.0, 0.0
			if px < x+r {
				dx = float64(x+r-px) - 0.5
			} else if px >= x+w-r {
				dx = float64(px-(x+w-r-1)) - 0.5
			}
			if py < y+r {
				dy = float64(y+r-py) - 0.5
			} else if py >= y+h-r {
				dy = float64(py-(y+h-r-1)) - 0.5
			}
			dist := math.Hypot(dx, dy)
			if dist > rf+0.5 {
				continue
			}
			t := (float64(px-x)/float64(w) + float64(py-y)/float64(h)) * 0.5
			c := blendColor(from, to, t)
			if dist > rf-0.5 {
				alpha := math.Max(0, math.Min(1, rf+0.5-dist))
				blendPixel(img, px, py, c, alpha)
			} else {
				img.SetRGBA(px, py, c)
			}
		}
	}
}

func drawPill(img *image.RGBA, face font.Face, text string, x, y, w, h int, bg, border, fg color.RGBA) {
	drawRoundedBox(img, x, y, w, h, h/2, bg, border)
	drawTextCenter(img, face, text, x+w/2, y+h/2+4, fg)
}

func drawFilledCircle(img *image.RGBA, cx, cy, r float32, c color.RGBA) {
	minX := int(math.Floor(float64(cx - r - 1)))
	maxX := int(math.Ceil(float64(cx + r + 1)))
	minY := int(math.Floor(float64(cy - r - 1)))
	maxY := int(math.Ceil(float64(cy + r + 1)))
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			d := math.Hypot(float64(float32(px)+0.5-cx), float64(float32(py)+0.5-cy))
			if d <= float64(r)+0.5 {
				alpha := math.Max(0, math.Min(1, float64(r)+0.5-d))
				blendPixel(img, px, py, c, alpha)
			}
		}
	}
}

func drawRadialGlow(img *image.RGBA, cx, cy, rx, ry int, c color.RGBA, maxAlpha float64) {
	b := img.Bounds()
	x0 := maxInt(b.Min.X, cx-rx)
	x1 := minInt(b.Max.X, cx+rx)
	y0 := maxInt(b.Min.Y, cy-ry)
	y1 := minInt(b.Max.Y, cy+ry)
	for py := y0; py < y1; py++ {
		dy := float64(py-cy) / float64(ry)
		for px := x0; px < x1; px++ {
			dx := float64(px-cx) / float64(rx)
			d2 := dx*dx + dy*dy
			if d2 >= 1.0 {
				continue
			}
			a := maxAlpha * (1.0 - d2) * (1.0 - d2)
			blendPixel(img, px, py, c, a)
		}
	}
}

func drawHLine(img *image.RGBA, x0, x1, y int, c color.RGBA) {
	for x := x0; x <= x1; x++ {
		img.SetRGBA(x, y, c)
	}
}

func drawDashedHLine(img *image.RGBA, x0, x1, y int, c color.RGBA, dash, gap int) {
	period := dash + gap
	for x := x0; x <= x1; x++ {
		if (x-x0)%period < dash {
			img.SetRGBA(x, y, c)
		}
	}
}

func drawRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			img.SetRGBA(px, py, c)
		}
	}
}

func blendPixel(img *image.RGBA, x, y int, c color.RGBA, alpha float64) {
	if !image.Pt(x, y).In(img.Bounds()) || alpha <= 0 {
		return
	}
	if alpha >= 1 {
		img.SetRGBA(x, y, c)
		return
	}
	dst := img.RGBAAt(x, y)
	inv := 1.0 - alpha
	img.SetRGBA(x, y, color.RGBA{
		R: uint8(float64(c.R)*alpha + float64(dst.R)*inv),
		G: uint8(float64(c.G)*alpha + float64(dst.G)*inv),
		B: uint8(float64(c.B)*alpha + float64(dst.B)*inv),
		A: 255,
	})
}

func blendColor(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	inv := 1.0 - t
	return color.RGBA{
		R: uint8(float64(a.R)*inv + float64(b.R)*t),
		G: uint8(float64(a.G)*inv + float64(b.G)*t),
		B: uint8(float64(a.B)*inv + float64(b.B)*t),
		A: 255,
	}
}

func measureText(face font.Face, s string) int {
	if face == nil {
		return 0
	}
	return font.MeasureString(face, s).Round()
}

func drawText(img *image.RGBA, face font.Face, s string, x, y int, c color.RGBA) {
	if face == nil {
		return
	}
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(c),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(s)
}

func drawTextRight(img *image.RGBA, face font.Face, s string, rightX, y int, c color.RGBA) {
	w := measureText(face, s)
	drawText(img, face, s, rightX-w, y, c)
}

func drawTextCenter(img *image.RGBA, face font.Face, s string, centerX, y int, c color.RGBA) {
	w := measureText(face, s)
	drawText(img, face, s, centerX-w/2, y, c)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func shortCity(region string) string {
	r := strings.ToLower(strings.TrimSpace(region))
	if r == "" {
		return ""
	}
	// Strip region prefix like ap-, us-, eu-, sa-, me-, af-, ca-, uk-, il-, mx- and trailing -1/-2
	parts := strings.Split(r, "-")
	if len(parts) >= 3 {
		city := parts[1]
		if city == "singapore" && IsID() {
			return "Singapura"
		}
		return strings.ToUpper(city[:1]) + city[1:]
	}
	return region
}

func buildRegionSummary(nodes []NodeState) string {
	seen := make(map[string]bool)
	var regs []string
	for _, n := range nodes {
		r := strings.TrimSpace(n.Meta.Region)
		if r != "" && !seen[r] {
			seen[r] = true
			regs = append(regs, r)
		}
	}
	if len(regs) == 0 {
		return ""
	}
	if len(regs) == 1 {
		return regs[0]
	}
	if len(regs) == 2 {
		return regs[0] + " ⇄ " + regs[1]
	}
	return fmt.Sprintf("%d OCI Regions", len(regs))
}

func truncateStr(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}
