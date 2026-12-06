# Hintavahti

[![CI](https://github.com/onniytikka/hintavahti/actions/workflows/ci.yml/badge.svg)](https://github.com/onniytikka/hintavahti/actions/workflows/ci.yml)

Finnish spot electricity prices and the cheapest time to use power: a **Go** API with a small
**React** page. It is the core of my Python project
[Sähkövahti](https://github.com/onniytikka/sahkovahti) rewritten in Go, to learn the language on
logic I already know and to compare the two.

![Hintavahti showing the cheapest three hours of a day (fictional sample prices)](docs/screenshot.png)

## What it does

- `GET /api/prices?date=YYYY-MM-DD` – every 15-minute price of one Finnish calendar day
  (default today). An empty list is a normal answer: tomorrow's prices appear around 14:00.
- `GET /api/cheapest?hours=1..24&date=…` – the cheapest run of consecutive hours, with its start,
  end and average price in €/MWh and c/kWh.
- `GET /api/health` – liveness check for Docker and monitoring.
- `/` – the React page: pick a day and how many hours you need; the cheapest window is shown in
  green on the day's price chart.

Prices come from [Elering's open API](https://dashboard.elering.ee/api) (Nord Pool day-ahead
prices, no key needed). `PRICE_SOURCE=sample` uses made-up prices instead, for offline demos,
tests and the screenshot above.

## How it is built

```
cmd/hintavahti/main.go     config from env, HTTP server with timeouts, graceful shutdown
internal/prices/           business logic, no HTTP:
  price.go                   Price type, exact decimal parsing into integer hundredths
  days.go                    Finnish calendar days in UTC (DST days are 23 and 25 hours)
  cheapest.go                O(n) sliding window for the cheapest run
  elering.go                 HTTP client for Elering, with timeout and context
  service.go                 Fetcher interface + in-memory cache (mutex, TTL)
  sample.go                  offline sample prices
internal/api/              HTTP handlers, JSON, request logging middleware
web/                       React + TypeScript + Vite page
```

Only the Go standard library is used: `net/http` routing (`"GET /api/prices"` patterns since Go
1.22), `encoding/json`, `log/slog`, `time`, `sync`.

## Main choices

- **Integers, not floats, for money.** Go has no Decimal type and `float64` cannot store 17.06
  exactly, so prices are parsed from the JSON text (`json.Number`) into hundredths of €/MWh
  (`int64`). Sums and comparisons are exact; floats appear only in the JSON output.
- **Finnish days, computed in Helsinki time.** A Finnish day starts at 22:00 or 21:00 UTC, and the
  days the clocks change are 23 or 25 hours long. `DayBounds` uses `AddDate(0, 0, 1)` in the
  Helsinki zone instead of adding 24 hours; the tests cover both DST days. `time/tzdata` is
  embedded so this also works on Windows and in a distroless container.
- **Interval length read from the data.** Since October 2025 prices are per 15 minutes (96 a
  day); before that, per hour. `Cheapest` works out the interval from the first two prices, so
  the same code handles both.
- **No database, an in-memory cache instead.** Sähkövahti stores prices in PostgreSQL with a
  scheduled ingest. Here prices are fetched on demand and cached: past days for good, today and
  tomorrow for 15 minutes. The cache is shared by concurrent requests, so it has a `sync.Mutex`,
  and the lock is not held during the network call. Trade-off: a restart empties the cache, and
  there is no history beyond what Elering serves.
- **Small interface where it is used.** `Service` depends on a one-method `Fetcher` interface;
  Elering, the offline sample and the test fakes all satisfy it.
- **Errors as values.** Bad input gives 400 with a JSON message, a failing price source gives 502,
  and the real error is logged with `slog`, not shown to the user.

## Python vs Go, on the same logic

| | Sähkövahti (Python) | Hintavahti (Go) |
|---|---|---|
| Exact prices | `Decimal(str(price))` | `json.Number` → `int64` hundredths |
| Finnish day | `zoneinfo` + `datetime.combine` | `time.LoadLocation` + `AddDate` |
| Web layer | Flask blueprint | `net/http` `ServeMux` patterns |
| Storage | PostgreSQL + scheduled ingest | in-memory cache with a mutex |
| Concurrency | one request per worker process | goroutine per request, shared cache |
| Deploy | Python image + Gunicorn | one static binary in a small distroless image |

## Run it

Needs Go 1.24+ and Node 22+ (`winget install GoLang.Go OpenJS.NodeJS.LTS` on Windows).

```bash
cd web && npm ci && npm run build && cd ..
go run ./cmd/hintavahti            # http://localhost:8080 (live prices)
PRICE_SOURCE=sample go run ./cmd/hintavahti   # offline; PowerShell: $env:PRICE_SOURCE="sample"
```

While changing the page, run `npm run dev` in `web/` too: Vite serves it on :5173 and forwards
`/api` to the Go server.

Docker: `docker build -t hintavahti . && docker run -p 8080:8080 hintavahti`

Tests: `go test -race -cover ./...` (no network: Elering is replaced by `httptest` servers and
fakes).

## Testing

Table-driven tests cover the sliding window (including ties, negative prices and a check against
a brute-force version for every window size), exact price parsing, Finnish day boundaries on
normal and both DST days, the Elering client against a local `httptest` server (query format,
sorting, HTTP errors, bad JSON), the cache (past days fetched once, today refetched after the
TTL), and every API route including bad input and a failing price source. CI runs `gofmt`,
`go vet`, the tests with the race detector, the TypeScript build and a Docker smoke test.

## Not done yet

- Tomorrow's prices: the page could check after 14:00 and say when they arrive.
- Prices with VAT and an electricity contract's margin, as Sähkövahti plans.
- Metrics (`/metrics` for Prometheus) and a cap on the cache size.

## How AI was used to build this

I chose the project and the design rules (port Sähkövahti's core, integers for money, no
database) and built it with Claude Code as a pair programmer. Go is a new language for me, so the
repo has the same coaching setup as my other projects (`.claude/skills`): explain each step, let
me write core logic myself, quiz me before committing. My study app, Vahti coach, explains this
code at file, function and line level.
