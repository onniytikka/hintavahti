# Hintavahti

Sähkövahti's core rewritten in Go, plus a React page. Built on 6.12.2026 to learn Go before
applying to SOK's Junior Product Engineer role (React + Go team). Onni is new to Go: he must be
able to explain every line in an interview, so explain Go concepts as they come up (interfaces,
errors as values, goroutines, mutexes, context, slices, struct tags, embedding).

# Working agreement
- Small steps; after each, explain what changed and why, plus one alternative not chosen.
- Every behaviour change gets a test, table-driven where it fits, including the failure case.
- `gofmt`, `go vet` and `go test -race ./...` must pass; `npm run build` too if web/ changed.
- Don't commit or push. Onni reviews the diff and commits himself.
- Standard library only on the Go side unless Onni agrees to a dependency.

# Workflow
`/next-step` (add `coach` to write the core logic himself) → `/check` → `/review` → `/quiz` →
Onni commits. `/explain <file or concept>` for interview prep.

# Design rules (don't break these)
- Money is `int64` hundredths of €/MWh, parsed from the JSON text; floats only in JSON output.
- Finnish days via `prices.DayBounds` (Helsinki time, AddDate); never add 24 hours.
- Interval length comes from the data (15 min now, 60 min before Oct 2025).
- `internal/prices` has no HTTP; `internal/api` has no business rules.
- Never hold the cache mutex during a network call.
- Tests never call Elering: use `httptest` or a fake `Fetcher`.

# Commands (Windows PowerShell, from the repo root)
- Tests: `go test -race -cover ./...` · Format: `gofmt -w .` · Vet: `go vet ./...`
- Run: `go run ./cmd/hintavahti` (offline: `$env:PRICE_SOURCE="sample"` first)
- Page: `cd web; npm ci; npm run build` (or `npm run dev` with the Go server running)
- Note: `-race` needs cgo and a C compiler on Windows; without one, use `go test ./...`.
