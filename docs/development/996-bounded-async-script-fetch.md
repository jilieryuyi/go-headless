# Stage 996 — Bounded async script fetch foundation

## Goal

Introduce an explicit concurrency capability contract and a bounded fetch worker pool for external async classic scripts, without allowing workers to mutate navigation state or access the JavaScript runtime.

## Implementation

- Add `ConcurrentResourceFetcher` as an opt-in capability. Existing custom `ResourceFetcher` implementations remain sequential unless they explicitly advertise concurrent safety.
- Let `HTTPResourceLoader` opt in because it delegates requests to the concurrency-safe `http.Client` and uses the mutex-protected navigation `ResourceBudget`.
- Add a bounded worker pool (maximum four workers) that fetches async external scripts and reports results in actual completion order.
- Keep fetch workers isolated from candidate mutation, request observer callbacks, and Goja execution.
- Cancel sibling fetches after a fetch failure and join all workers before returning.
- Add colocated tests for completion order, worker bounds, candidate isolation, and non-opted custom fetchers.

## Current boundary

The worker-pool primitive is implemented and tested in the existing page-pipeline test file, but it is not yet wired into `executeDocumentScripts`. Navigation still uses the sequential fallback. This avoids claiming browser-accurate async execution before the scheduler has a complete byte-budget reservation and commit/execution policy.

## Next increment

- Integrate async fetches while parser-blocking scripts are processed.
- Reserve aggregate script-source bytes safely across concurrent fetches.
- Commit completed resources and execute their JavaScript serially in completion order on the navigation goroutine.
- Execute defer scripts after parsing in document order.
- Ensure navigation cancellation cancels and joins the worker pool.

## Validation

- [x] Explicit concurrent-fetch capability contract.
- [x] Bounded worker pool and completion-order result collection.
- [x] Failure cancellation and worker join.
- [x] Tests cover completion order, worker bounds, and candidate isolation.
- [ ] Focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
