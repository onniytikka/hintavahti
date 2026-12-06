package prices

import (
	"testing"
	"time"
)

func TestDayBounds(t *testing.T) {
	tests := []struct {
		day        string
		wantStart  string
		wantLength time.Duration
	}{
		{"2026-12-06", "2026-12-05T22:00:00Z", 24 * time.Hour}, // winter: UTC+2
		{"2026-07-01", "2026-06-30T21:00:00Z", 24 * time.Hour}, // summer: UTC+3
		{"2026-03-29", "2026-03-28T22:00:00Z", 23 * time.Hour}, // clocks go forward
		{"2026-10-25", "2026-10-24T21:00:00Z", 25 * time.Hour}, // clocks go back
	}
	for _, tt := range tests {
		day, err := ParseDay(tt.day)
		if err != nil {
			t.Fatal(err)
		}
		start, end := DayBounds(day)
		if start.Format(time.RFC3339) != tt.wantStart || end.Sub(start) != tt.wantLength {
			t.Errorf("%s: got %s + %s, want %s + %s", tt.day, start.Format(time.RFC3339), end.Sub(start), tt.wantStart, tt.wantLength)
		}
	}
}

func TestToday(t *testing.T) {
	// 23:30 UTC on 5 December is already 6 December in Finland.
	now := time.Date(2026, 12, 5, 23, 30, 0, 0, time.UTC)
	if got := Today(now).Format(time.DateOnly); got != "2026-12-06" {
		t.Errorf("Today = %s, want 2026-12-06", got)
	}
}
