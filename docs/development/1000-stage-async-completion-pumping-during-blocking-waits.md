

# Stage 1000 — Async completion pumping during blocking resource waits

**Status: planned; implementation and regression coverage not yet committed.**

## Finding

The current navigation loop drains completed external async-script fetches at safe Runtime-owner boundaries between parser-blocking and defer script tasks. However, fetching an external parser-blocking/defer script is still synchronous on the navigation goroutine. While that fetch is pending, already-completed async scripts cannot be committed and executed. The current implementation therefore provides DOMContentLoaded independence from pending async fetches, but not prompt async task execution during every blocking resource wait.

## Scope and acceptance criteria

- [ ] Add a navigation-owned wait/pump primitive that waits for one required external script fetch while also observing completed async-script results.
- [ ] Keep all candidate resource commits, script execution, lifecycle dispatch, and Runtime access on the navigation/Runtime-owner path; fetch workers must return Go-owned snapshots only.
- [ ] Preserve parser-blocking and defer ordering; async scripts execute in fetch-completion order at safe checkpoints and never interrupt an executing script.
- [ ] Preserve cancellation, navigation-generation checks, aggregate byte budgets, bounded worker counts, and Runtime-owner shutdown behavior.
- [ ] Ensure an async completion cannot deadlock a required fetch, fill an unbounded queue, or cause a late candidate mutation after navigation cancellation.
- [ ] Add deterministic tests in the existing page_pipeline_test.go or page_test.go module test files; do not create a new test file.
- [ ] Verify focused tests, CGO_ENABLED=0 go test ./..., race tests, CGO_ENABLED=0 go vet ./..., and exact-head Linux/macOS/Windows CI. Repair failures and continue.

## Explicit non-goals

This increment does not implement module scripts, full browser event-loop task sources, rendering-blocking stylesheets beyond the current parser-blocking model, or full WHATWG scheduling conformance.
