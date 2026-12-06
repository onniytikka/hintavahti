package prices

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"time"
)

// DefaultEleringURL is Elering's open price API (Nord Pool day-ahead prices, no API key).
//
// Response shape: {"success": true, "data": {"fi": [{"timestamp": 1795471200, "price": 17.06}, ...]}}
// timestamp is the interval start in Unix seconds (UTC); price is EUR/MWh.
const DefaultEleringURL = "https://dashboard.elering.ee/api/nps/price"

// Elering fetches prices over HTTP. BaseURL is a field so tests can point it at a fake server.
type Elering struct {
	BaseURL string
	HTTP    *http.Client
}

// NewElering returns a client with a timeout: a call to another service must never hang forever.
func NewElering() *Elering {
	return &Elering{BaseURL: DefaultEleringURL, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

type eleringResponse struct {
	Success bool `json:"success"`
	Data    map[string][]struct {
		Timestamp int64 `json:"timestamp"`
		// json.Number keeps the number as text ("17.06"), so it can be read exactly
		// into hundredths instead of going through a float.
		Price json.Number `json:"price"`
	} `json:"data"`
}

// Fetch downloads the prices for one area between start and end (UTC), sorted by time.
func (e *Elering) Fetch(ctx context.Context, area string, start, end time.Time) ([]Price, error) {
	q := url.Values{}
	q.Set("start", start.UTC().Format("2006-01-02T15:04:05.000Z"))
	// Elering's end is inclusive, so ask up to one millisecond before the exclusive end.
	q.Set("end", end.Add(-time.Millisecond).UTC().Format("2006-01-02T15:04:05.000Z"))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.BaseURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := e.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("elering: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("elering: HTTP %d", resp.StatusCode)
	}
	return ParseElering(resp.Body, area)
}

// ParseElering turns an Elering response body into prices for one area.
func ParseElering(body io.Reader, area string) ([]Price, error) {
	var r eleringResponse
	dec := json.NewDecoder(body)
	dec.UseNumber()
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("elering: bad JSON: %w", err)
	}
	if !r.Success {
		return nil, errors.New("elering: unsuccessful response")
	}
	rows := r.Data[area]
	out := make([]Price, 0, len(rows))
	for _, row := range rows {
		h, err := ParseHundredths(row.Price.String())
		if err != nil {
			return nil, fmt.Errorf("elering: %w", err)
		}
		out = append(out, Price{StartsAt: time.Unix(row.Timestamp, 0).UTC(), Hundredths: h})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartsAt.Before(out[j].StartsAt) })
	return out, nil
}
