package cam

import (
	"strings"

	"github.com/shopspring/decimal"
)

var (
	minStepEps = decimal.NewFromFloat(0.01)
	one        = decimal.NewFromInt(1)
	two        = decimal.NewFromInt(2)
	hundred    = decimal.NewFromInt(100)
)

func parseDecimal(s string) (decimal.Decimal, bool) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return decimal.Zero, false
	}
	d, err := decimal.NewFromString(trimmed)
	if err != nil {
		return decimal.Zero, false
	}
	return d, true
}

func round2(d decimal.Decimal) decimal.Decimal {
	r := d.Round(2)
	if r.IsZero() {
		return decimal.Zero
	}
	return r
}

func formatFixed2Trim(d decimal.Decimal) string {
	s := round2(d).String()
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

func coordFloat(d decimal.Decimal) float64 {
	f, _ := round2(d).Float64()
	return f
}

func formatCoord(d decimal.Decimal) string {
	return formatFixed2Trim(d)
}

func formatFeed(d decimal.Decimal) string {
	return formatFixed2Trim(d)
}
