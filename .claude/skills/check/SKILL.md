---
name: check
description: Run lint, formatting check and tests, and summarise the result.
disable-model-invocation: true
---

Run, in order: `gofmt -l .` (must print nothing), `go vet ./...`, `go test -race ./...`, and if web/ changed `npm run build` in web/
Report one line per step (pass/fail). For failures, show the shortest useful error and propose a
fix, but don't apply it unless Onni says so.
