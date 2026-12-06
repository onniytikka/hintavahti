package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/onniytikka/hintavahti/internal/prices"
)

type failingFetcher struct{}

func (failingFetcher) Fetch(context.Context, string, time.Time, time.Time) ([]prices.Price, error) {
	return nil, errors.New("down")
}

func get(t *testing.T, f prices.Fetcher, url string) (int, map[string]any) {
	t.Helper()
	svc := prices.NewService(f, "fi")
	rec := httptest.NewRecorder()
	Handler(svc, "").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s: response is not JSON: %s", url, rec.Body.String())
	}
	return rec.Code, body
}

func TestHealth(t *testing.T) {
	if code, body := get(t, prices.Sample{}, "/api/health"); code != 200 || body["status"] != "ok" {
		t.Errorf("got %d %v", code, body)
	}
}

func TestPrices(t *testing.T) {
	code, body := get(t, prices.Sample{}, "/api/prices?date=2026-12-06")
	if code != 200 || body["date"] != "2026-12-06" || len(body["prices"].([]any)) != 96 {
		t.Errorf("got %d, date %v, %d prices", code, body["date"], len(body["prices"].([]any)))
	}
}

func TestCheapest(t *testing.T) {
	code, body := get(t, prices.Sample{}, "/api/cheapest?date=2026-12-06&hours=3")
	if code != 200 || body["hours"] != float64(3) || len(body["prices"].([]any)) != 12 {
		t.Errorf("got %d %v", code, body)
	}
}

func TestBadInput(t *testing.T) {
	for _, url := range []string{
		"/api/cheapest?hours=0",
		"/api/cheapest?hours=25",
		"/api/cheapest?hours=abc",
		"/api/cheapest?hours=2&date=6.12.2026",
		"/api/prices?date=2026-13-01",
	} {
		if code, body := get(t, prices.Sample{}, url); code != 400 || body["error"] == nil {
			t.Errorf("%s: got %d %v, want 400 with an error", url, code, body)
		}
	}
}

func TestUpstreamFailureIs502(t *testing.T) {
	if code, _ := get(t, failingFetcher{}, "/api/prices?date=2026-12-06"); code != http.StatusBadGateway {
		t.Errorf("got %d, want 502", code)
	}
}

func TestWrongMethodIs405(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler(prices.NewService(prices.Sample{}, "fi"), "").ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/prices", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("got %d, want 405", rec.Code)
	}
}
