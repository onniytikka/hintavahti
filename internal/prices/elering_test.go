package prices

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sampleBody = `{"success": true, "data": {"fi": [
  {"timestamp": 1796599800, "price": 20.1},
  {"timestamp": 1796598000, "price": 17.06},
  {"timestamp": 1796598900, "price": -1.5}
]}}`

func TestParseEleringSortsAndKeepsExactPrices(t *testing.T) {
	ps, err := ParseElering(strings.NewReader(sampleBody), "fi")
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{1706, -150, 2010} // sorted by time, read exactly
	for i, p := range ps {
		if p.Hundredths != want[i] {
			t.Errorf("price %d = %d, want %d", i, p.Hundredths, want[i])
		}
	}
	if !ps[0].StartsAt.Before(ps[1].StartsAt) {
		t.Error("prices are not sorted by time")
	}
}

func TestParseEleringErrors(t *testing.T) {
	for name, body := range map[string]string{
		"not json":     `<html>`,
		"unsuccessful": `{"success": false, "data": {}}`,
		"bad price":    `{"success": true, "data": {"fi": [{"timestamp": 1, "price": 1.234}]}}`,
	} {
		if _, err := ParseElering(strings.NewReader(body), "fi"); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	ps, err := ParseElering(strings.NewReader(`{"success": true, "data": {"ee": []}}`), "fi")
	if err != nil || len(ps) != 0 {
		t.Errorf("missing area should be an empty list, got %v, %v", ps, err)
	}
}

// httptest.NewServer starts a real local HTTP server, so the whole client is tested
// without calling the real API.
func TestEleringFetch(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Write([]byte(sampleBody))
	}))
	defer srv.Close()

	e := &Elering{BaseURL: srv.URL, HTTP: srv.Client()}
	start := time.Date(2026, 12, 5, 22, 0, 0, 0, time.UTC)
	ps, err := e.Fetch(context.Background(), "fi", start, start.Add(24*time.Hour))
	if err != nil || len(ps) != 3 {
		t.Fatalf("got %d prices, err %v", len(ps), err)
	}
	if !strings.Contains(gotQuery, "start=2026-12-05T22%3A00%3A00.000Z") ||
		!strings.Contains(gotQuery, "end=2026-12-06T21%3A59%3A59.999Z") {
		t.Errorf("unexpected query: %s", gotQuery)
	}
}

func TestEleringFetchHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	e := &Elering{BaseURL: srv.URL, HTTP: srv.Client()}
	if _, err := e.Fetch(context.Background(), "fi", time.Now(), time.Now()); err == nil || !strings.Contains(err.Error(), "503") {
		t.Errorf("expected HTTP 503 error, got %v", err)
	}
}
