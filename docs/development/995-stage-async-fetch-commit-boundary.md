# Stage 995 — Async fetch and navigation commit boundary

## Goal

Prepare external classic-script loading for bounded concurrency without allowing fetch workers to mutate candidate navigation state or invoke page callbacks.

## Implementation

- Introduce a fetched-script result containing the immutable resource response and request/response notification snapshots.
- Move network I/O and snapshot construction into `fetchScriptResource`.
- Move request notification and `candidate.loadedResources` mutation into `commitFetchedScriptResource`, which is called by the navigation goroutine.
- Preserve the existing sequential behavior by keeping `fetchScriptForCandidateWithLimit` as a fetch-then-commit adapter.
- Add a regression test proving fetch alone has no navigation-visible side effects and commit applies them exactly once.
- Keep the test in `page_pipeline_test.go`.

## Safety constraints for the next increment

- Share only the concurrency-safe `ResourceBudget` with fetch workers.
- Do not share mutable candidate slices, request observer callbacks, DOM state, or the Goja runtime with workers.
- Bound worker count and per-resource bytes; enforce the aggregate script source limit before executing any fetched source.
- Collect fetch completions and perform candidate mutations, notifications, and JavaScript execution serially on the navigation goroutine.
- Cancel and join all workers when navigation is superseded or cancelled.

## Validation

- [x] Fetch and commit responsibilities are separated.
- [x] Existing sequential loading routes through the new boundary.
- [x] Regression coverage verifies side-effect isolation.
- [ ] Run focused/full tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- [ ] Add bounded async fetch workers and execute async scripts in completion order.
- [ ] Execute defer scripts after parsing in document order.
