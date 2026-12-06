package prices

import (
	"time"
	// Embeds the time zone database in the binary. Without it, LoadLocation fails on
	// Windows and in minimal Docker images that have no /usr/share/zoneinfo.
	_ "time/tzdata"
)

// Helsinki is Finnish time. Prices are in UTC, but people ask about Finnish calendar days.
var Helsinki = mustLoad("Europe/Helsinki")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err) // can't happen: the zone database is embedded above
	}
	return loc
}

// ParseDay reads a YYYY-MM-DD date as a Finnish calendar day.
func ParseDay(s string) (time.Time, error) {
	return time.ParseInLocation(time.DateOnly, s, Helsinki)
}

// Today is the current Finnish calendar day (at local midnight).
func Today(now time.Time) time.Time {
	y, m, d := now.In(Helsinki).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, Helsinki)
}

// DayBounds returns the UTC start (inclusive) and end (exclusive) of one Finnish day.
//
// Finnish midnight is 22:00 or 21:00 UTC depending on daylight saving time, and the
// days when the clocks change are 23 or 25 hours long. AddDate(0, 0, 1) moves to the
// next calendar day in Helsinki time, so those days come out right; adding 24 hours
// would not.
func DayBounds(day time.Time) (start, end time.Time) {
	y, m, d := day.In(Helsinki).Date()
	local := time.Date(y, m, d, 0, 0, 0, 0, Helsinki)
	return local.UTC(), local.AddDate(0, 0, 1).UTC()
}
