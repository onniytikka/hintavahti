// Package prices holds the business logic: Finnish days, spot prices and the cheapest window.
package prices

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Price is one market interval. Since October 2025 Nord Pool intervals are 15 minutes.
//
// The price is stored as an integer number of hundredths of a euro per MWh
// (17.06 €/MWh -> 1706). Go has no Decimal type, and float64 cannot hold 17.06
// exactly, so integers keep sums and comparisons exact. The Python version used
// Decimal for the same reason.
type Price struct {
	StartsAt   time.Time
	Hundredths int64
}

// EurMWh returns the price as a float for JSON output only.
func (p Price) EurMWh() float64 { return float64(p.Hundredths) / 100 }

// ParseHundredths turns a decimal string such as "17.06", "-0.5" or "120" into hundredths.
// It rejects more than two decimals instead of rounding silently.
func ParseHundredths(s string) (int64, error) {
	s = strings.TrimSpace(s)
	negative := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")

	whole, frac, hasDot := strings.Cut(s, ".")
	if whole == "" || (hasDot && frac == "") || len(frac) > 2 {
		return 0, fmt.Errorf("price %q is not a number with at most two decimals", s)
	}
	for len(frac) < 2 {
		frac += "0"
	}
	n, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("price %q: %w", s, err)
	}
	if negative {
		n = -n
	}
	return n, nil
}
