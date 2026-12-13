package protocol

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// AccountTierLimits returns Always Free A1 Flex limits for Free Tier vs PAYG.
// Free Tier: 2 OCPU / 12 GB RAM (1,500 OCPU-h / 9,000 GB-h per month).
// PAYG:      4 OCPU / 24 GB RAM (3,000 OCPU-h / 18,000 GB-h per month).
func AccountTierLimits(tier string) (ocpuLim, ramLim, ocpuHourLim, gbHourLim float64) {
	if strings.EqualFold(strings.TrimSpace(tier), "free") {
		return 2, 12, 1500, 9000
	}
	return 4, 24, 3000, 18000
}

// ApplyAccountTier normalizes account tier, OCPU/RAM limits, and A1 monthly hour caps on a FinOpsSnapshot.
func ApplyAccountTier(snap *FinOpsSnapshot, tier, source string) {
	if snap == nil {
		return
	}
	t := strings.ToLower(strings.TrimSpace(tier))
	if t != "free" {
		t = "payg"
	}
	ocpuLim, ramLim, ocpuHLim, gbHLim := AccountTierLimits(t)
	snap.Account = t
	if source != "" {
		snap.AccountSource = source
	}
	snap.OCPULimit = ocpuLim
	snap.RAMGBLimit = ramLim

	for si := range snap.Sections {
		if snap.Sections[si].ID != "a1_hours" {
			continue
		}
		for ri := range snap.Sections[si].Rows {
			row := &snap.Sections[si].Rows[ri]
			if len(row.Cells) < 4 {
				continue
			}
			lim := ocpuHLim
			if row.Cells[0] == "GB-h" {
				lim = gbHLim
			}
			row.Cells[3] = fmtCommaInt(lim)
			if row.Values == nil {
				row.Values = map[string]interface{}{}
			}
			row.Values["limit"] = lim
			proj := toFloat64(row.Values["projected"])
			if proj > lim {
				row.Status = "warn"
			} else {
				row.Status = "ok"
			}
		}
	}
}

func toFloat64(v interface{}) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case json.Number:
		f, _ := x.Float64()
		return f
	default:
		return 0
	}
}

func fmtCommaInt(v float64) string {
	n := int64(math.Round(v))
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		b.WriteString(s[i : i+3])
		if i+3 < len(s) {
			b.WriteByte(',')
		}
	}
	return b.String()
}
