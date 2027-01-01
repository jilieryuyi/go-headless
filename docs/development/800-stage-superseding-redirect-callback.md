# Stage 800 — Superseding navigation during redirect policy callback

**Status: regression test committed; exact-head verification pending**

## Context

`Navigate` relies on `http.Client.Do` for redirects. A redirect policy callback (`CheckRedirect`) executes between redirect hops and can be user-supplied through `WithHTTPClient`. A newer navigation must cancel the older candidate even while it is paused inside that callback; once released, the stale candidate must not dispatch request callbacks or overwrite the newer committed page.

## Goals and acceptance criteria

- [ ] Use a custom `http.Client.CheckRedirect` with channel barriers to pause the older navigation between redirect hops.
- [ ] Start a newer navigation while the old redirect callback is paused; verify the newer navigation commits.
- [ ] Release the old callback and verify the old navigation returns an error rather than succeeding.
- [ ] Verify only the newer response reaches OnRequest and only the newer document triggers OnChange/OnLoad.
- [ ] Verify final Document/URL/title/status/headers belong to the newer navigation.
- [ ] Keep the regression test beside `page.go` in root `page_test.go`.
- [ ] Update stage archive, master plan, and roadmap; inspect exact-head Actions without waiting.

## Implementation sequence

1. [x] Inspect current redirect flow and existing supersession/callback tests.
2. [x] Archive this plan before implementation.
3. [ ] Add deterministic CheckRedirect barrier regression test.
4. [ ] Change production code only if the regression demonstrates a stale commit/callback or cancellation-handle defect.
5. [ ] Record exact Actions state and honest local test limitations.

## Invariants

- A valid newer navigation increments the generation and cancels the previous navigation context.
- A stale redirect candidate cannot emit OnRequest or commit a document after a newer navigation has won.
- An older navigation's deferred cleanup cannot clear a newer navigation's cancellation handle.
- Callback counts are synchronized because the two Navigate calls execute concurrently.

## Constraints

- Use channels, not sleeps, to order the race.
- Do not alter the caller-supplied HTTP client's redirect policy.
- CI queue/failure must not block subsequent work.
- Do not claim tests passed unless actually executed.
## Progress

- Regression test commit: [d6355a2](https://github.com/jilieryuyi/go-headless/commit/d6355a24ee5536b78dcfbfca7f3be1981c31671a).
- The test pauses the old redirect policy callback, commits a newer navigation, then releases the old callback and checks stale navigation failure, callback isolation, and final URL/title/status/header.
- Local Go focused/race/full tests and vet remain unrun; exact-head Actions status pending.

## CI and validation

- Regression-head Actions run [50557968730](https://github.com/jilieryuyi/go-headless/actions/runs/50557968730) is queued (run 7020); master-plan run [50557991376](https://github.com/jilieryuyi/go-headless/actions/runs/50557991376) is queued (run 7022). No workflow run was returned for the roadmap commit `cdcfdee33e4b59c64560f27fa82dec8d932056f8`.
- Local Go focused/race/full tests and vet were not executed; no passing result is claimed.
