

# Stage 1007 — Async completion pumping during blocking resource waits

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; FULL VALIDATION PENDING.**

## Finding

The navigation loop now pumps completed external async-script fetches while both parser-blocking and defer script resources are pending. Fetch workers return fetched-resource snapshots; candidate commits and script execution remain on the navigation/Runtime-owner path. Cancellation and Runtime-owner shutdown cancel and join the required fetch worker before the navigation path exits.

## Scope and acceptance criteria

- [x] Add a navigation-owned wait/pump primitive that waits for one required external script fetch while also observing completed async-script results.
- [x] Keep candidate resource commits and script execution on the navigation path; required-fetch workers return Go-owned fetched-resource snapshots only.
- [x] Preserve parser-blocking and defer ordering; async scripts execute in fetch-completion order at safe checkpoints and never interrupt an executing script.
- [x] Revalidate the aggregate source-byte budget after a required fetch completes, because async scripts may consume budget while that fetch is in flight; add a regression covering the concurrent over-budget case.
- [x] Enforce the aggregate script-source ceiling during concurrent reads with a child `ResourceBudget` that reserves against the navigation budget; include prior parser-session bytes and all inline sources when deriving the external-source allowance.
- [x] Race child script-budget reservations against direct navigation-budget reservations to verify both paths share one atomic aggregate ceiling.
- [x] Clarify the custom `ResourceFetcher` contract: enforce the per-response `maxBytes` ceiling and reserve each retained chunk before storing it; verify parent-budget rejection does not increment child usage.
- [x] Verify the sequential async-fetch helper cancels sibling work after a budget failure and does not return until all started workers have exited.
- [x] Reuse the existing fetch context, candidate budget, bounded async worker pool, and Runtime-owner shutdown checks; cancellation now cancels and joins the required fetch worker.
- [x] Add a colocated cancellation regression with required and async fetches overlapping; verify prompt cancellation, joined fetches, and no late candidate resource commit. Runtime-owner shutdown is covered by a colocated overlapping-fetch regression.
- [x] Add deterministic regression coverage to the existing page_pipeline_test.go; no new test file created.
- [x] Verify Runtime-owner shutdown serializes with completion producers, drains queued completion closures, rejects late enqueues, and does not apply pending completions after shutdown starts.
- [x] Verify the bounded Runtime-owner completion queue rejects overflow immediately without blocking producers, then drains remaining entries during shutdown.
- [ ] Verify focused tests, CGO_ENABLED=0 go test ./..., race tests, CGO_ENABLED=0 go vet ./..., and exact-head Linux/macOS/Windows CI. Repair failures and continue.

Implementation commits: `64259cc`, `d9dacf1`, `fe0de9b`, `61f42f8` (defer wait pumping), `86628bc` (overlapping-fetch cancellation regression), and `d5d429c` (cancel and join the required fetch worker on early exit). The latest implementation/test commits are `8bcc984` (hierarchical budgets), `10e6198` (shared script budget wiring), `133b344` (concurrent child-budget regression), and `96cdc16` (budget contract docs), and `942520c` (concurrent parent/child reservation regression), `4043707` (fetcher contract), and `03ebf18` (parent rejection regression), `8b9cf72` (async worker join after budget failure), `a6e0117` (Runtime-owner completion drain regression), and `0002252` (completion queue saturation regression). Exact-head CI is queued; no passing result is claimed.

## Explicit non-goals

This increment does not implement module scripts, full browser event-loop task sources, rendering-blocking stylesheets beyond the current parser-blocking model, or full WHATWG scheduling conformance.
