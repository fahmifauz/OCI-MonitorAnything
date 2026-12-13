package telegram

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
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

const (
	chartCanvasW = 1080
	chartCanvasH = 840
)

var (
	// Obsidian Platinum Cyan — Luxury Enterprise Palette
	colCanvas    = color.RGBA{7, 9, 14, 255}      // #07090e anodized obsidian
	colCard      = color.RGBA{14, 18, 27, 255}    // #0e121b graphite glass card
	colCardSheen = color.RGBA{203, 213, 225, 255} // brushed platinum top highlight
	colElevated  = color.RGBA{20, 25, 37, 255}    // #141925 elevated chip
	colBorder    = color.RGBA{34, 42, 58, 255}    // #222a3a hairline border
	colGrid      = color.RGBA{24, 31, 46, 255}    // #181f2e subtle grid
	colTextPri   = color.RGBA{248, 250, 252, 255} // #f8fafc pure platinum
	colTextSec   = color.RGBA{203, 213, 225, 255} // #cbd5e1 brushed silver
	colTextMuted = color.RGBA{124, 138, 158, 255} // #7c8a9e cool muted slate
	colTextDim   = color.RGBA{78, 92, 112, 255}   // #4e5c70 micro footer

	colCyan     = color.RGBA{56, 189, 248, 255}  // #38bdf8 surgical ice-cyan
	colPlatinum = color.RGBA{203, 213, 225, 255} // #cbd5e1 brushed platinum silver
	colTeal     = color.RGBA{34, 211, 238, 255}  // #22d3ee crisp aqua-cyan
	colSilver   = color.RGBA{148, 163, 184, 255} // #94a3b8 satin titanium
	colIce      = color.RGBA{125, 211, 252, 255} // #7dd3fc luminous frost sky
	colAmber    = color.RGBA{245, 158, 11, 255}  // #f59e0b semantic warning
	colRose     = color.RGBA{244, 63, 94, 255}   // #f43f5e semantic critical
)

type fontBank struct {
	sansReg  *opentype.Font
	sansSemi *opentype.Font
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

func getFonts() (*fontBank, error) {
	fontsOnce.Do(func() {
		sr, err := opentype.Parse(fontInterRegular)
		if err != nil {
			fontsErr = fmt.Errorf("parse Inter-Regular: %w", err)
			return
		}
		ss, err := opentype.Parse(fontInterSemiBold)
		if err != nil {
			ss = sr
		}
		sb, err := opentype.Parse(fontInterBold)
		if err != nil {
			sb = ss
		}
		mr, err := opentype.Parse(fontMonoRegular)
		if err != nil {
			mr = sr
		}
		mb, err := opentype.Parse(fontMonoBold)
		if err != nil {
			mb = mr
		}
		fonts = &fontBank{
			sansReg:  sr,
			sansSemi: ss,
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
	case "ss":
		src = fb.sansSemi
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
		Hinting: font.HintingNone,
	})
	if err != nil {
		return nil
	}
	fb.faces[key] = f
	return f
}

func getBaseCanvas(fb *fontBank) *image.RGBA {
	baseCanvasOnce.Do(func() {
		img := image.NewRGBA(image.Rect(0, 0, chartCanvasW, chartCanvasH))
		draw.Draw(img, img.Bounds(), &image.Uniform{colCanvas}, image.Point{}, draw.Src)

		// Restrained Platinum + Ice-Cyan ambient mist
		drawRadialGlow(img, 180, -30, 540, 270, colPlatinum, 0.065)
		drawRadialGlow(img, 940, 90, 500, 280, colCyan, 0.095)
		drawRadialGlow(img, 840, chartCanvasH+20, 500, 240, colTeal, 0.055)

		// Official Zenith Taper (#20) brand emblem (top-left)
		if logoImg, err := png.Decode(bytes.NewReader(embeddedLogoMarkPNG)); err == nil {
			b := logoImg.Bounds()
			draw.Draw(img, image.Rect(36, 25, 36+b.Dx(), 25+b.Dy()), logoImg, b.Min, draw.Over)
		} else {
			drawRoundedBox(img, 36, 25, 48, 48, 13, colElevated, colBorder)
			drawTextCenter(img, fb.face("sb", 24), "O", 36+24, 57, colTextPri)
		}

		// Two large vertical glass hero cards (CPU & Memory)
		drawGlassCard(img, 36, 98, chartCanvasW-72, 342, 22)
		drawGlassCard(img, 36, 458, chartCanvasW-72, 342, 22)

		baseCanvas = img
	})
	return baseCanvas
}

// RenderFleetChartPNG renders a mobile-first 1080x840 flagship telemetry card
// focused exclusively on large, razor-sharp CPU & Memory smooth area charts.
func RenderFleetChartPNG(snap FleetSnapshot, seriesMap map[string][]protocol.MetricSample, rangeLabel string) ([]byte, error) {
	fb, err := getFonts()
	if err != nil {
		return nil, err
	}

	bgCanvas := getBaseCanvas(fb)
	img := image.NewRGBA(image.Rect(0, 0, chartCanvasW, chartCanvasH))
	copy(img.Pix, bgCanvas.Pix)

	cfg := GetConfig()

	// 1. Clean Executive Header (y=26..76)
	drawText(img, fb.face("sb", 24), cfg.AppName, 96, 48, colTextPri)
	subTxt := fmt.Sprintf("%s  ·  %s",
		L("Server Telemetry", "Telemetri Server"),
		RangeLabel(rangeLabel),
	)
	drawText(img, fb.face("ss", 14.5), subTxt, 96, 69, colTextSec)

	// Right header: Concrete Node/Alert Status pill + Local Timestamp
	online := snap.Summary.NodesOnline
	total := snap.Summary.NodesTotal
	if total == 0 {
		total = len(snap.Nodes)
		online = len(snap.Nodes)
	}
	pillCol := colCyan
	pillTxt := fmt.Sprintf("%d/%d %s", online, total, L("NODES ONLINE", "SERVER AKTIF"))
	if total == 1 {
		pillTxt = fmt.Sprintf("%d/%d %s", online, total, L("NODE ONLINE", "SERVER AKTIF"))
	}
	if snap.Summary.AlertsActive > 0 {
		pillCol = colAmber
		if snap.Summary.HealthScore < 70 {
			pillCol = colRose
		}
		pillTxt = fmt.Sprintf("%d %s", snap.Summary.AlertsActive, L("ACTIVE ALERTS", "PERINGATAN AKTIF"))
		if snap.Summary.AlertsActive == 1 {
			pillTxt = fmt.Sprintf("1 %s", L("ACTIVE ALERT", "PERINGATAN AKTIF"))
		}
	} else if online < total {
		pillCol = colAmber
		if online == 0 {
			pillCol = colRose
		}
	}
	pillFace := fb.face("mb", 13.0)
	pillW := measureText(pillFace, pillTxt) + 42
	pillX := chartCanvasW - 36 - pillW
	drawRoundedBox(img, pillX, 26, pillW, 30, 15, blendColor(colCard, pillCol, 0.14), blendColor(colBorder, pillCol, 0.45))
	drawFilledCircle(img, float32(pillX+16), 41, 4.2, pillCol)
	pillTextCol := colTextPri
	if pillCol != colCyan {
		pillTextCol = pillCol
	}
	drawText(img, pillFace, pillTxt, pillX+28, 45, pillTextCol)

	nowStr := FormatDateTime(NowLocal(), " · ")
	drawTextRight(img, fb.face("mr", 13), nowStr, chartCanvasW-36, 72, colTextMuted)

	// 2. Align series for up to 4 nodes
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

	cpuColors := []color.RGBA{colCyan, colPlatinum, colIce, colAmber}
	ramColors := []color.RGBA{colTeal, colSilver, colIce, colAmber}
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

	// Fleet spec caption for each hero card
	totalCores := 0
	var totalRAM uint64
	for _, n := range snap.Nodes {
		totalCores += n.Meta.CPUCores
		totalRAM += n.Meta.RAMTotalBytes
	}
	cpuSub := fmt.Sprintf("%d %s · %d OCPU", len(snap.Nodes), L("servers", "server"), totalCores)
	if len(snap.Nodes) == 1 {
		cpuSub = fmt.Sprintf("1 %s · %d OCPU", L("server", "server"), totalCores)
	}
	ramSub := fmt.Sprintf("%.0f GiB %s", float64(totalRAM)/(1024*1024*1024), L("total capacity", "kapasitas total"))

	// 3. Draw Hero Card 1 (CPU) & Hero Card 2 (Memory)
	cardW := chartCanvasW - 72
	drawHeroChartCard(img, fb, 36, 98, cardW, 342, L("CPU Utilization", "Penggunaan CPU"), cpuSub, colCyan, baseTS, cpuSeries, "%", true)
	drawHeroChartCard(img, fb, 36, 458, cardW, 342, L("Memory Utilization", "Penggunaan Memori"), ramSub, colPlatinum, baseTS, ramSeries, "%", true)

	// 4. Minimal Micro-Footer (y=822)
	curr := snap.Summary.Currency
	if curr == "" {
		curr = "USD"
	}
	footLeft := L("Always Free  ·  $0/mo", "Always Free  ·  $0/bln")
	if snap.Summary.CostMTDTotal > 0.009 {
		footLeft = fmt.Sprintf("%s %.2f MTD", curr, snap.Summary.CostMTDTotal)
	}
	if cfg.PortalURL != "" {
		cleanHost := strings.TrimPrefix(strings.TrimPrefix(cfg.PortalURL, "https://"), "http://")
		footLeft = cleanHost + "  ·  " + footLeft
	}
	drawText(img, fb.face("mr", 12.5), footLeft, 36, chartCanvasH-15, colTextDim)

	footRight := buildRegionSummary(snap.Nodes)
	if footRight != "" {
		drawTextRight(img, fb.face("mr", 12.5), footRight, chartCanvasW-36, chartCanvasH-15, colTextDim)
	}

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

// smartPercentMax chooses a balanced ceiling (40, 60, 80, or 100) so typical
// Always Free workloads (~18–35%) breathe gracefully instead of looking flat at the bottom.
func smartPercentMax(series []chartSeries) (maxY float64, ticks []float64) {
	peak := 0.0
	for _, s := range series {
		_, _, p := seriesStats(s.Values)
		if p > peak {
			peak = p
		}
	}
	switch {
	case peak <= 32:
		return 40, []float64{0, 10, 20, 30, 40}
	case peak <= 52:
		return 60, []float64{0, 20, 40, 60}
	case peak <= 72:
		return 80, []float64{0, 20, 40, 60, 80}
	default:
		return 100, []float64{0, 25, 50, 75, 100}
	}
}

func drawHeroChartCard(
	img *image.RGBA,
	fb *fontBank,
	x, y, w, h int,
	title, subtitle string,
	accent color.RGBA,
	ts []int64,
	series []chartSeries,
	unit string,
	showIdleLine bool,
) {
	// Top-left card title + accent bar
	drawRoundedBox(img, x+24, y+24, 5, 42, 2, accent, accent)
	drawText(img, fb.face("sb", 22), title, x+40, y+43, colTextPri)
	drawText(img, fb.face("sr", 14), subtitle, x+40, y+64, colTextMuted)

	// Top-right large readable server readout chips (right-to-left)
	chipRight := x + w - 24
	nameFace := fb.face("ss", 14.5)
	valFace := fb.face("mb", 21)
	maxChips := len(series)
	if maxChips > 3 {
		maxChips = 3
	}
	nameMax := 18
	if maxChips >= 3 {
		nameMax = 12
	}
	for i := maxChips - 1; i >= 0; i-- {
		s := series[i]
		nowV, _, _ := seriesStats(s.Values)
		nameTxt := truncateStr(s.Label, nameMax)
		valTxt := fmt.Sprintf("%.1f%s", nowV, unit)
		nw := measureText(nameFace, nameTxt)
		vw := measureText(valFace, valTxt)
		chipW := 14 + 12 + nw + 12 + vw + 16
		chipX := chipRight - chipW
		chipY := y + 23
		chipH := 44

		drawRoundedBox(img, chipX, chipY, chipW, chipH, 12, colElevated, blendColor(colBorder, s.Color, 0.35))
		drawFilledCircle(img, float32(chipX+16), float32(chipY+chipH/2), 4.5, s.Color)
		drawText(img, nameFace, nameTxt, chipX+28, chipY+27, colTextSec)
		drawTextRight(img, valFace, valTxt, chipX+chipW-14, chipY+28, colTextPri)
		chipRight = chipX - 12
	}

	// Plot bounds (wide & generous for crystal-clear mobile readability)
	px := x + 68
	py := y + 94
	pw := w - 98
	ph := h - 166

	maxY, yTicks := smartPercentMax(series)

	// Subtle horizontal hairlines + crisp Y-axis percentage labels
	yFace := fb.face("mr", 13.5)
	for idx, tv := range yTicks {
		frac := tv / maxY
		gy := py + int(math.Round(float64(ph)*(1.0-frac)))
		if idx == 0 {
			drawHLine(img, px, px+pw, gy, colBorder)
		} else {
			drawDashedHLine(img, px, px+pw, gy, colGrid, 4, 6)
		}
		lblCol := colTextMuted
		if showIdleLine && tv == 20 {
			lblCol = blendColor(colTextMuted, colAmber, 0.45)
		}
		drawTextRight(img, yFace, fmt.Sprintf("%.0f%%", tv), px-12, gy+5, lblCol)
	}

	// Optional subtle OCI 20% idle guardrail line (clean, zero overlap with curves)
	if showIdleLine && maxY >= 40 {
		iy := py + int(math.Round(float64(ph)*(1.0-20.0/maxY)))
		idleCol := blendColor(colCard, colAmber, 0.36)
		drawDashedHLine(img, px, px+pw, iy, idleCol, 6, 6)
	}

	loc := GetConfig().Location
	if len(ts) >= 2 && len(series) > 0 {
		// Draw series back-to-front so primary node stays sharpest on top
		for i := len(series) - 1; i >= 0; i-- {
			topAlpha := 0.22
			if i == 0 {
				topAlpha = 0.28
			}
			drawSmoothGradientSeries(img, px, py, pw, ph, series[i].Values, maxY, series[i].Color, topAlpha)
		}

		// Crisp X-axis timestamps (5 evenly spaced ticks)
		xFace := fb.face("mr", 13.5)
		tickIdx := []int{0, len(ts) / 4, len(ts) / 2, (len(ts) * 3) / 4, len(ts) - 1}
		for idx, ti := range tickIdx {
			tx := px + int(math.Round(float64(ti)/float64(len(ts)-1)*float64(pw)))
			lbl := time.Unix(ts[ti], 0).In(loc).Format("15:04")
			if idx == 0 {
				drawText(img, xFace, lbl, tx, py+ph+24, colTextMuted)
			} else if idx == len(tickIdx)-1 {
				drawTextRight(img, xFace, lbl, tx, py+ph+24, colTextMuted)
			} else {
				drawTextCenter(img, xFace, lbl, tx, py+ph+24, colTextMuted)
			}
		}
	} else {
		drawTextCenter(img, fb.face("mr", 15), L("Collecting telemetry samples...", "Mengumpulkan sampel telemetri..."), px+pw/2, py+ph/2, colTextMuted)
	}

	// Bottom divider + clean per-server avg/peak strip + idle line legend on far right
	divY := y + h - 42
	drawHLine(img, x+24, x+w-24, divY, colGrid)

	statY := y + h - 17
	cursorX := x + 28
	sNameFace := fb.face("ss", 13.5)
	sValFace := fb.face("mr", 13)
	for i := 0; i < len(series) && i < 3; i++ {
		s := series[i]
		_, avg, peak := seriesStats(s.Values)
		drawFilledCircle(img, float32(cursorX), float32(statY-4), 4.0, s.Color)
		cursorX += 11
		lbl := truncateStr(s.Label, nameMax)
		drawText(img, sNameFace, lbl, cursorX, statY, colTextSec)
		cursorX += measureText(sNameFace, lbl) + 10

		statTxt := fmt.Sprintf("%s %.1f%s · %s %.1f%s",
			L("avg", "rerata"), avg, unit,
			L("peak", "puncak"), peak, unit,
		)
		drawText(img, sValFace, statTxt, cursorX, statY, colTextMuted)
		cursorX += measureText(sValFace, statTxt) + 26
	}
	if showIdleLine && maxY >= 40 && len(series) <= 2 {
		legendTxt := L("--- 20% OCI idle", "--- batas idle 20%")
		drawTextRight(img, fb.face("mr", 12), legendTxt, x+w-24, statY, blendColor(colTextMuted, colAmber, 0.55))
	}
}

/* ===========================
   Smooth Spline & Vertical Gradient Rendering
   =========================== */

type fPoint struct {
	x, y float64
}

// downsampleSeries averages buckets cleanly when there are many samples so curves stay smooth & organic.
func downsampleSeries(vals []float64, maxPts int) []float64 {
	n := len(vals)
	if n <= maxPts || maxPts < 4 {
		out := make([]float64, n)
		copy(out, vals)
		return out
	}
	out := make([]float64, maxPts)
	out[0] = vals[0]
	out[maxPts-1] = vals[n-1]
	for i := 1; i < maxPts-1; i++ {
		start := int(math.Floor(float64(i) * float64(n-1) / float64(maxPts-1)))
		end := int(math.Ceil(float64(i+1) * float64(n-1) / float64(maxPts-1)))
		if end <= start {
			end = start + 1
		}
		if end > n {
			end = n
		}
		var sum float64
		for k := start; k < end; k++ {
			sum += vals[k]
		}
		out[i] = sum / float64(end-start)
	}
	return out
}

// monotoneCubicInterpolate produces silky-smooth spline points that never overshoot data bounds.
func monotoneCubicInterpolate(knots []fPoint, stepsPerSeg int) []fPoint {
	n := len(knots)
	if n < 2 {
		return knots
	}
	if n == 2 {
		return knots
	}
	dx := make([]float64, n-1)
	dy := make([]float64, n-1)
	slope := make([]float64, n-1)
	for i := 0; i < n-1; i++ {
		dx[i] = knots[i+1].x - knots[i].x
		dy[i] = knots[i+1].y - knots[i].y
		if dx[i] != 0 {
			slope[i] = dy[i] / dx[i]
		}
	}
	m := make([]float64, n)
	m[0] = slope[0]
	m[n-1] = slope[n-2]
	for i := 1; i < n-1; i++ {
		if slope[i-1]*slope[i] <= 0 {
			m[i] = 0
		} else {
			w1 := 2*dx[i] + dx[i-1]
			w2 := dx[i] + 2*dx[i-1]
			m[i] = (w1 + w2) / (w1/slope[i-1] + w2/slope[i])
		}
	}

	out := make([]fPoint, 0, (n-1)*stepsPerSeg+1)
	for i := 0; i < n-1; i++ {
		h := dx[i]
		for s := 0; s < stepsPerSeg; s++ {
			t := float64(s) / float64(stepsPerSeg)
			t2 := t * t
			t3 := t2 * t
			h00 := 2*t3 - 3*t2 + 1
			h10 := t3 - 2*t2 + t
			h01 := -2*t3 + 3*t2
			h11 := t3 - t2
			x := knots[i].x + t*h
			y := h00*knots[i].y + h10*h*m[i] + h01*knots[i+1].y + h11*h*m[i+1]
			out = append(out, fPoint{x: x, y: y})
		}
	}
	out = append(out, knots[n-1])
	return out
}

func drawSmoothGradientSeries(img *image.RGBA, px, py, pw, ph int, vals []float64, maxY float64, col color.RGBA, topAlpha float64) {
	if len(vals) < 2 {
		return
	}
	sampled := downsampleSeries(vals, 44)
	knots := make([]fPoint, len(sampled))
	for i, v := range sampled {
		clamped := math.Max(0, math.Min(maxY, v))
		knots[i] = fPoint{
			x: float64(px) + float64(i)/float64(len(sampled)-1)*float64(pw),
			y: float64(py+ph) - (clamped/maxY)*float64(ph),
		}
	}
	pts := monotoneCubicInterpolate(knots, 6)
	if len(pts) < 2 {
		return
	}

	// Clamp interpolated Y strictly within plot box
	minYVal := float64(py)
	maxYVal := float64(py + ph)
	topYBound := py + ph
	for i := range pts {
		if pts[i].y < minYVal {
			pts[i].y = minYVal
		}
		if pts[i].y > maxYVal {
			pts[i].y = maxYVal
		}
		if int(pts[i].y) < topYBound {
			topYBound = int(pts[i].y)
		}
	}

	// 1. True Vertical Linear-Gradient Area Fill (luminous under curve -> transparent at baseline)
	mask := image.NewAlpha(image.Rect(0, 0, pw+1, ph+1))
	ras := vector.NewRasterizer(pw+1, ph+1)
	ras.MoveTo(float32(pts[0].x-float64(px)), float32(ph))
	for _, p := range pts {
		ras.LineTo(float32(p.x-float64(px)), float32(p.y-float64(py)))
	}
	ras.LineTo(float32(pts[len(pts)-1].x-float64(px)), float32(ph))
	ras.ClosePath()
	ras.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})

	// Precompute curve top Y per X column for curve-hugging vertical fade
	curveTop := make([]float64, pw+1)
	for i := range curveTop {
		curveTop[i] = float64(ph)
	}
	for i := 0; i < len(pts)-1; i++ {
		x0 := int(math.Floor(pts[i].x - float64(px)))
		x1 := int(math.Ceil(pts[i+1].x - float64(px)))
		if x0 < 0 {
			x0 = 0
		}
		if x1 > pw {
			x1 = pw
		}
		for cx := x0; cx <= x1; cx++ {
			frac := 0.0
			if pts[i+1].x != pts[i].x {
				frac = (float64(cx) - (pts[i].x - float64(px))) / (pts[i+1].x - pts[i].x)
			}
			frac = math.Max(0, math.Min(1, frac))
			cy := (pts[i].y + frac*(pts[i+1].y-pts[i].y)) - float64(py)
			if cy < curveTop[cx] {
				curveTop[cx] = cy
			}
		}
	}

	startLY := maxInt(0, topYBound-py-1)
	for ly := startLY; ly < ph; ly++ {
		for lx := 0; lx <= pw; lx++ {
			ma := mask.AlphaAt(lx, ly).A
			if ma == 0 {
				continue
			}
			span := float64(ph) - curveTop[lx]
			if span < 1 {
				span = 1
			}
			dist := math.Max(0, float64(ly)-curveTop[lx]) / span
			fade := math.Pow(math.Max(0, 1.0-dist), 1.65)
			alpha := topAlpha * fade * (float64(ma) / 255.0)
			if alpha > 0.002 {
				blendPixel(img, px+lx, py+ly, col, alpha)
			}
		}
	}

	// 2. Soft Outer Glow Stroke (subtle neon bloom behind the line)
	drawPolylineStroke(img, pts, 3.6, color.NRGBA{col.R, col.G, col.B, 42})

	// 3. Crisp Anti-Aliased Main Stroke (2.8px)
	drawPolylineStroke(img, pts, 1.45, color.NRGBA{col.R, col.G, col.B, 255})

	// 4. Live Beacon Endpoint Dot
	last := pts[len(pts)-1]
	drawRadialGlow(img, int(math.Round(last.x)), int(math.Round(last.y)), 13, 13, col, 0.38)
	drawFilledCircle(img, float32(last.x), float32(last.y), 6.2, colCard)
	drawFilledCircle(img, float32(last.x), float32(last.y), 4.2, col)
	drawFilledCircle(img, float32(last.x), float32(last.y), 1.8, colTextPri)
}

func drawPolylineStroke(img *image.RGBA, pts []fPoint, half float32, col color.NRGBA) {
	ras := vector.NewRasterizer(img.Bounds().Dx(), img.Bounds().Dy())
	for i := 0; i < len(pts)-1; i++ {
		x0, y0 := float32(pts[i].x), float32(pts[i].y)
		x1, y1 := float32(pts[i+1].x), float32(pts[i+1].y)
		dx, dy := x1-x0, y1-y0
		l := float32(math.Hypot(float64(dx), float64(dy)))
		if l < 0.01 {
			continue
		}
		nx, ny := -dy/l*half, dx/l*half
		ras.MoveTo(x0+nx, y0+ny)
		ras.LineTo(x1+nx, y1+ny)
		ras.LineTo(x1-nx, y1-ny)
		ras.LineTo(x0-nx, y0-ny)
		ras.ClosePath()
	}
	ras.Draw(img, img.Bounds(), &image.Uniform{col}, image.Point{})
}

/* ===========================
   Low-level Anti-Aliased Glass & Shape Primitives
   =========================== */

func drawGlassCard(img *image.RGBA, x, y, w, h, r int) {
	drawRoundedBox(img, x, y, w, h, r, colCard, colBorder)
	// Subtle 1px brushed platinum top-edge sheen
	sheen := blendColor(colBorder, colCardSheen, 0.28)
	if w > 2*r+4 {
		drawHLine(img, x+r+2, x+w-r-3, y, sheen)
	}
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
	rf := float64(r)
	corners := [4]struct{ x0, y0, cx, cy int }{
		{x, y, x + r, y + r},
		{x + w - r, y, x + w - r - 1, y + r},
		{x, y + h - r, x + r, y + h - r - 1},
		{x + w - r, y + h - r, x + w - r - 1, y + h - r - 1},
	}
	for _, co := range corners {
		for py := co.y0; py < co.y0+r; py++ {
			var dy float64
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
	sort.Strings(regs)
	if len(regs) == 0 {
		return ""
	}
	if len(regs) == 1 {
		return regs[0]
	}
	if len(regs) == 2 {
		return regs[0] + "  ·  " + regs[1]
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
