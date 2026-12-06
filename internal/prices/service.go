package prices

import (
	"context"
	"sync"
	"time"
)

// Fetcher is anything that can return prices for a time range. Elering implements it;
// tests and the offline demo use their own. Defining the interface where it is USED,
// not where it is implemented, is the usual Go style.
type Fetcher interface {
	Fetch(ctx context.Context, area string, start, end time.Time) ([]Price, error)
}

// Service answers questions about one Finnish day and caches the answers in memory.
//
// There is no database: prices are fetched on demand and kept for a while. A past day
// never changes, so it is cached until the process restarts; today and tomorrow are
// refetched after TTL, because tomorrow's prices appear around 14:00 Finnish time.
type Service struct {
	Fetcher Fetcher
	Area    string
	TTL     time.Duration
	Now     func() time.Time // replaceable in tests

	mu    sync.Mutex // handlers run concurrently, so the map needs a lock
	cache map[string]cached
}

type cached struct {
	prices    []Price
	fetchedAt time.Time
}

// NewService returns a Service with a 15-minute cache.
func NewService(f Fetcher, area string) *Service {
	return &Service{Fetcher: f, Area: area, TTL: 15 * time.Minute, Now: time.Now, cache: map[string]cached{}}
}

// Day returns all prices of one Finnish calendar day, oldest first.
// An empty slice is a normal answer (for example tomorrow before 14:00).
func (s *Service) Day(ctx context.Context, day time.Time) ([]Price, error) {
	key := day.In(Helsinki).Format(time.DateOnly)
	now := s.Now()

	s.mu.Lock()
	c, found := s.cache[key]
	s.mu.Unlock()
	start, end := DayBounds(day)
	past := !end.After(now)
	if found && (past || now.Sub(c.fetchedAt) < s.TTL) {
		return c.prices, nil
	}

	// The lock is NOT held during the network call, so one slow fetch doesn't block
	// requests for other days. Two requests for the same day may both fetch; that is
	// harmless here and keeps the code simple.
	prices, err := s.Fetcher.Fetch(ctx, s.Area, start, end)
	if err != nil {
		return nil, err
	}
	if len(prices) > 0 || !past {
		s.mu.Lock()
		s.cache[key] = cached{prices: prices, fetchedAt: now}
		s.mu.Unlock()
	}
	return prices, nil
}

// Window is the cheapest run of consecutive intervals.
type Window struct {
	Prices            []Price
	AverageHundredths int64 // rounded average, hundredths of €/MWh
	End               time.Time
}

// Cheapest finds the cheapest `hours`-long window on one day. ok is false when the day
// doesn't have enough prices yet.
func (s *Service) Cheapest(ctx context.Context, day time.Time, hours int) (w Window, ok bool, err error) {
	ps, err := s.Day(ctx, day)
	if err != nil || len(ps) == 0 {
		return Window{}, false, err
	}
	// Work out the interval length from the data (15 min now, 60 min before Oct 2025),
	// so the same code handles both.
	interval := time.Hour
	if len(ps) > 1 {
		interval = ps[1].StartsAt.Sub(ps[0].StartsAt)
	}
	size := int(time.Duration(hours) * time.Hour / interval)

	values := make([]int64, len(ps))
	for i, p := range ps {
		values[i] = p.Hundredths
	}
	start, sum, ok, err := CheapestWindow(values, size)
	if err != nil || !ok {
		return Window{}, false, err
	}
	chosen := ps[start : start+size]
	return Window{
		Prices:            chosen,
		AverageHundredths: roundDiv(sum, int64(size)),
		End:               chosen[len(chosen)-1].StartsAt.Add(interval),
	}, true, nil
}

// roundDiv divides and rounds half away from zero (integer division in Go truncates).
func roundDiv(a, b int64) int64 {
	if (a < 0) != (b < 0) {
		return (a - b/2) / b
	}
	return (a + b/2) / b
}
