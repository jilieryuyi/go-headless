# Stage 792 — Page.Eval cancellation boundaries and Runtime recovery

**Status: regression tests committed; exact-head verification pending**

## Context

`runPageJavaScriptValue` checks `ctx.Err()` before starting Goja, installs a context watcher for an active execution, joins that watcher before clearing the interrupt, and only then returns the Runtime for reuse. Existing tests cover mutation persistence on cancellation, but do not explicitly prove that a pre-canceled context executes no JavaScript or that the same page Runtime remains usable after an interrupted Eval.

## Goals and acceptance criteria

- [ ] A context canceled before Eval starts returns an error matching the context cause.
- [ ] A pre-canceled Eval executes no JavaScript, performs no DOM mutation, and dispatches no OnChange.
- [ ] A script interrupted during Eval returns the caller cancellation error.
- [ ] After interruption, a subsequent Eval on the same page Runtime succeeds and can read/write the active document.
- [ ] Verify post-recovery DOM state and callback counts; keep tests in root page_test.go beside page.go.
- [x] Update docs/roadmap.md and docs/development/000-development-plan.md with test commit and progress.
- [ ] Run focused/race/full CGO-disabled tests and vet only where executable; never claim unrun checks passed.

## Implementation sequence

1. [x] Inspect Eval's context precheck and Goja watcher join/ClearInterrupt ordering.
2. [x] Archive this bounded plan before implementation.
3. [ ] Add pre-canceled-context no-execution regression in root page_test.go.
4. [ ] Add interrupted-Eval then successful-Eval Runtime reuse regression in root page_test.go.
5. [ ] Run focused Eval tests, `go test -race ./...`, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` when a Go environment is available.
6. [ ] Record exact-head Actions status, update master plan/roadmap, then continue regardless of queued/failed CI.

## Contract

- A context canceled before Eval starts must not enter the JavaScript runtime.
- A canceled running script may retain DOM mutations completed before interruption; Eval reports the cancellation cause.
- The interrupt watcher must terminate before `ClearInterrupt` and before another execution uses the persistent Runtime.
- A subsequent Eval must not inherit a stale interrupt.

## Constraints

- Preserve the persistent Goja Runtime and current lock ordering.
- Keep callbacks outside `jsMu` and `navMu`.
- Keep Page tests beside `page.go` in root `page_test.go`.
- CI queue/failure does not block further development.

## Progress

- Base HEAD: `064969a6d5368b6e998fe6e6fefe166aec722089`.
- Stage 791 exact-head Actions run [50556713973](https://github.com/jilieryuyi/go-headless/actions/runs/50556713973) was queued at last check; no local Go execution is available through the current connector path.

- Regression test commit: [5275bca](https://github.com/jilieryuyi/go-headless/commit/5275bca2e80160a9d57b9f87f8c38e3a433f2925).
- Tests have not yet been executed locally; no pass is claimed.

- Master plan update: [c132b03](https://github.com/jilieryuyi/go-headless/commit/c132b0303605982b956a8004f6bed30992675e4a).
- Roadmap update: [1473d7a](https://github.com/jilieryuyi/go-headless/commit/1473d7aba0aa4d7cd303f9daaa302d0c0ea4a6fb).
- Stage 792 exact-head Actions run [50556848060](https://github.com/jilieryuyi/go-headless/actions/runs/50556848060) is queued (checked 2026-12-20); no conclusion is available. Stage 791 run [50556713973](https://github.com/jilieryuyi/go-headless/actions/runs/50556713973) is also queued.
- Local focused/race/full tests and vet remain unrun; no local pass is claimed.
