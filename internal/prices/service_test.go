package prices

import (
	"context"
	"errors"
	"testing"
	"time"
)

// countingFetcher returns fixed 15-minute prices and counts how often it was called.
type countingFetcher struct {
	values []int64
	calls  int
	err    error
}

func (f *countingFetcher) Fetch(_ context.Context, _ string, start, _ time.Time) ([]Price, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	out := make([]Price, len(f.values))
	for i, v := range f.values {
		out[i] = Price{StartsAt: start.Add(time.Duration(i) * 15 * time.Minute), Hundredths: v}
	}
	return out, nil
}

func newTestService(f Fetcher, now time.Time) *Service {
	s := NewService(f, "fi")
	s.Now = func() time.Time { return now }
	return s
}

func TestCheapestUsesIntervalLength(t *testing.T) {
	// Eight 15-minute prices; the cheapest full hour is intervals 2-5 (1+1+2+2 = 6, average 1.5 -> 2).
	f := &countingFetcher{values: []int64{10, 10, 1, 1, 2, 2, 2, 2}}
	day, _ := ParseDay("2026-12-06")
	s := newTestService(f, time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC))

	w, ok, err := s.Cheapest(context.Background(), day, 1)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if len(w.Prices) != 4 || w.Prices[0].Hundredths != 1 || w.AverageHundredths != 2 {
		t.Errorf("got %d prices starting at %d, average %d", len(w.Prices), w.Prices[0].Hundredths, w.AverageHundredths)
	}
	if got := w.End.Sub(w.Prices[0].StartsAt); got != time.Hour {
		t.Errorf("window length %s, want 1h", got)
	}
}

func TestCheapestNotEnoughPrices(t *testing.T) {
	s := newTestService(&countingFetcher{values: []int64{1, 2}}, time.Now())
	_, ok, err := s.Cheapest(context.Background(), Today(time.Now()), 3)
	if ok || err != nil {
		t.Errorf("want not found without error, got ok=%v err=%v", ok, err)
	}
}

func TestDayCachesPastDaysForever(t *testing.T) {
	f := &countingFetcher{values: []int64{1}}
	s := newTestService(f, time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC))
	day, _ := ParseDay("2026-12-06")
	for i := 0; i < 3; i++ {
		s.Day(context.Background(), day)
	}
	if f.calls != 1 {
		t.Errorf("past day fetched %d times, want 1", f.calls)
	}
}

func TestDayRefetchesTodayAfterTTL(t *testing.T) {
	f := &countingFetcher{values: []int64{1}}
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s := newTestService(f, now)
	day := Today(now)

	s.Day(context.Background(), day)
	s.Day(context.Background(), day) // within TTL: cached
	now = now.Add(20 * time.Minute)
	s.Now = func() time.Time { return now }
	s.Day(context.Background(), day) // TTL passed: fetched again
	if f.calls != 2 {
		t.Errorf("fetched %d times, want 2", f.calls)
	}
}

func TestDayPassesErrorsOn(t *testing.T) {
	boom := errors.New("down")
	s := newTestService(&countingFetcher{err: boom}, time.Now())
	if _, err := s.Day(context.Background(), Today(time.Now())); !errors.Is(err, boom) {
		t.Errorf("got %v, want %v", err, boom)
	}
}

func TestSampleGivesOneDayOf15MinutePrices(t *testing.T) {
	day, _ := ParseDay("2026-12-06")
	start, end := DayBounds(day)
	ps, _ := Sample{}.Fetch(context.Background(), "fi", start, end)
	if len(ps) != 96 {
		t.Errorf("got %d prices, want 96", len(ps))
	}
}
