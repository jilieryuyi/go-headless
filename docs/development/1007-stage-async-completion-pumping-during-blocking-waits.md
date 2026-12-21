

# Stage 1007 — Async completion pumping during blocking resource waits

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; FULL VALIDATION PENDING.**

## Finding

The current navigation loop drains completed external async-script fetches at safe Runtime-owner boundaries between parser-blocking and defer script tasks. However, fetching an external parser-blocking/defer script is still synchronous on the navigation goroutine. While that fetch is pending, already-completed async scripts cannot be committed and executed. The current implementation therefore provides DOMContentLoaded independence from pending async fetches, but not prompt async task execution during every blocking resource wait.

## Scope and acceptance criteria

- [x] Add a navigation-owned wait/pump primitive that waits for one required external script fetch while also observing completed async-script results.
- [x] Keep candidate resource commits and script execution on the navigation path; required-fetch workers return Go-owned fetched-resource snapshots only.
- [x] Preserve parser-blocking and defer ordering; async scripts execute in fetch-completion order at safe checkpoints and never interrupt an executing script.
- [x] Reuse the existing fetch context, candidate budget, bounded async worker pool, and Runtime-owner shutdown checks; dedicated cancellation/race validation remains pending.
- [ ] Stress cancellation and owner shutdown while required and async fetches are simultaneously in flight; verify no late candidate mutation or goroutine leak.
- [x] Add deterministic regression coverage to the existing page_pipeline_test.go; no new test file created.
- [ ] Verify focused tests, CGO_ENABLED=0 go test ./..., race tests, CGO_ENABLED=0 go vet ./..., and exact-head Linux/macOS/Windows CI. Repair failures and continue.

Implementation commits: `64259cc` (navigation pump), `d9dacf1` (colocated regression), and `fe0de9b` (drain already-delivered async completions before advancing the required script sequence). Exact-head push workflow [50761105568](https://github.com/jilieryuyi/go-headless/actions/runs/50761105568) is queued; no passing result is claimed.

## Explicit non-goals

This increment does not implement module scripts, full browser event-loop task sources, rendering-blocking stylesheets beyond the current parser-blocking model, or full WHATWG scheduling conformance.
