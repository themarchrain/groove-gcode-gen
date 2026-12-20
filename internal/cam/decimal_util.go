package cam

import (
	"strings"

	"github.com/shopspring/decimal"
)

var (
	minStepEps = decimal.NewFromFloat(0.001)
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

func round3(d decimal.Decimal) decimal.Decimal {
	r := d.Round(3)
	if r.IsZero() {
		return decimal.Zero
	}
	return r
}

func coordFloat(d decimal.Decimal) float64 {
	f, _ := round3(d).Float64()
	return f
}

func formatCoord(d decimal.Decimal) string {
	return round3(d).StringFixed(3)
}

func formatFeed(d decimal.Decimal) string {
	s := d.Round(4).String()
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}
