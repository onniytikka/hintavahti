// Package api is the HTTP layer: it reads query parameters, calls the prices package
// and writes JSON. The rules live in the prices package, not here.
package api

import (
	"encoding/json"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/onniytikka/hintavahti/internal/prices"
)

// Handler returns all routes. Go 1.22+ routing understands "METHOD /path" patterns,
// so no web framework is needed.
func Handler(svc *prices.Service, webDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health)
	mux.HandleFunc("GET /api/prices", pricesHandler(svc))
	mux.HandleFunc("GET /api/cheapest", cheapestHandler(svc))
	if webDir != "" {
		// The built React app (web/dist). In development Vite serves it instead.
		mux.Handle("GET /", http.FileServer(http.Dir(webDir)))
	}
	return logRequests(mux)
}

type priceJSON struct {
	StartsAt string  `json:"starts_at"`
	EurMWh   float64 `json:"eur_mwh"`
	CentKWh  float64 `json:"c_kwh"`
}

func toJSON(ps []prices.Price) []priceJSON {
	out := make([]priceJSON, len(ps)) // never nil, so an empty day encodes as [] not null
	for i, p := range ps {
		out[i] = priceJSON{
			StartsAt: p.StartsAt.Format(time.RFC3339),
			EurMWh:   p.EurMWh(),
			CentKWh:  round3(p.EurMWh() / 10), // 1 €/MWh = 0.1 c/kWh
		}
	}
	return out
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func pricesHandler(svc *prices.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		day, ok := requestedDay(w, r, svc)
		if !ok {
			return
		}
		ps, err := svc.Day(r.Context(), day)
		if err != nil {
			upstreamError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"area":   svc.Area,
			"date":   day.Format(time.DateOnly),
			"prices": toJSON(ps),
		})
	}
}

func cheapestHandler(svc *prices.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hours, err := strconv.Atoi(r.URL.Query().Get("hours"))
		if err != nil || hours < 1 || hours > 24 {
			writeError(w, http.StatusBadRequest, "hours must be a whole number from 1 to 24")
			return
		}
		day, ok := requestedDay(w, r, svc)
		if !ok {
			return
		}
		win, found, err := svc.Cheapest(r.Context(), day, hours)
		if err != nil {
			upstreamError(w, err)
			return
		}
		if !found {
			writeError(w, http.StatusNotFound, "not enough prices for "+day.Format(time.DateOnly))
			return
		}
		avg := float64(win.AverageHundredths) / 100
		writeJSON(w, http.StatusOK, map[string]any{
			"area":        svc.Area,
			"date":        day.Format(time.DateOnly),
			"hours":       hours,
			"starts_at":   win.Prices[0].StartsAt.Format(time.RFC3339),
			"ends_at":     win.End.Format(time.RFC3339),
			"average_eur": avg,
			"average_c":   round3(avg / 10),
			"prices":      toJSON(win.Prices),
		})
	}
}

// requestedDay reads ?date=YYYY-MM-DD (Finnish today if missing). On a bad date it
// writes the 400 response itself and returns ok=false.
func requestedDay(w http.ResponseWriter, r *http.Request, svc *prices.Service) (time.Time, bool) {
	raw := r.URL.Query().Get("date")
	if raw == "" {
		return prices.Today(svc.Now()), true
	}
	day, err := prices.ParseDay(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be in YYYY-MM-DD format")
		return time.Time{}, false
	}
	return day, true
}

func upstreamError(w http.ResponseWriter, err error) {
	slog.Error("price source failed", "err", err)
	writeError(w, http.StatusBadGateway, "price source is unavailable, try again shortly")
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the status is already sent; nothing useful to do on error
}

func round3(f float64) float64 { return math.Round(f*1000) / 1000 }

// logRequests is middleware: it wraps a handler and logs every request with its duration.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "took", time.Since(start))
	})
}
