# Stage 795 — Superseding navigation failure isolation

**Status: regression test committed; exact-head verification pending**

## Context

Existing coverage verifies that the latest navigation intent wins, that a newer navigation cancels an older request, and that an older navigation's deferred cleanup does not clear the newer cancellation handle. A remaining boundary deserves explicit coverage: once a newer valid navigation supersedes an older candidate, the newer candidate itself may fail (for example, an HTTP error or script execution error). The previously committed page must remain intact, and the older superseded candidate must never commit later.

## Goals and acceptance criteria

- [ ] Start from a committed stable page and record its Document identity, URL, title, status, and response headers.
- [ ] Start a gated older candidate and wait until its request is active.
- [ ] Start a newer candidate that deterministically fails during supported classic script execution.
- [x] Verify the newer candidate reports a script execution failure and the older candidate reports supersession.
- [ ] Release the older response after both outcomes and verify it cannot commit.
- [x] Verify the stable committed Document identity, URL, title, status, and response headers remain unchanged.
- [x] Verify failed/superseded candidates emit neither OnChange nor OnLoad.
- [ ] Keep the regression in root `page_test.go` beside `page.go`.
- [ ] Update this archive, master plan, and roadmap with commit and exact-head CI state.

## Implementation sequence

1. [x] Inspect `Navigate` generation checks, deferred cancellation cleanup, commit locking, and existing navigation supersession tests.
2. [x] Archive this focused plan before adding the regression.
3. [x] Add a gated HTTP-server test with channel-based ordering (no sleep-based ordering).
4. [x] Confirm no production change is required for the covered invariant.
5. [ ] Run focused/race/full CGO-disabled tests and vet when a Go environment is available; otherwise record exact-head Actions honestly.
6. [ ] Update master plan and roadmap; CI queue/failure does not block subsequent work.

## Contract

- A valid newer navigation intent supersedes all older uncommitted candidates, even if the newer candidate later fails.
- Failed and superseded candidates do not replace the last committed Document/Runtime/URL/status/headers and do not emit OnChange or OnLoad.
- A late response from a superseded candidate cannot commit after the newer candidate has failed.
- The committed page remains usable by subsequent Eval after candidate failures.

## Constraints

- Preserve `navSeq` as the final stale-candidate guard even when context cancellation races.
- Preserve lock order (`navMu` then `jsMu` at commit); never reverse it.
- Never invoke user callbacks while holding either lock.
- Use deterministic channels for server-side ordering; avoid sleeps as synchronization.
- CI queue/failure does not block continued development.

## Progress

- Base HEAD: `821d4a1e4df6964dffb4e544bd5c715d33af1baf`.
- Stage 794 exact-head Actions run [50557186261](https://github.com/jilieryuyi/go-headless/actions/runs/50557186261) was queued at last check; local Go tests/race/vet are not available through the current connector path.

- Regression test commit: [d81cc6e](https://github.com/jilieryuyi/go-headless/commit/d81cc6e3ff9131cc535b96c373cdf0c80e968033).
- The test asserts that a late response from the superseded request cannot commit after the newer script candidate fails.
- Exact-head Actions lookup returned no run at the time of the first check; recheck after documentation commits. Local Go tests/race/vet remain unrun.

- Regression-head Actions run [50557327281](https://github.com/jilieryuyi/go-headless/actions/runs/50557327281) is queued (run 6979); master-plan commit run [50557353491](https://github.com/jilieryuyi/go-headless/actions/runs/50557353491) is also queued (run 6981). Roadmap-head lookup did not yet return a run. No local test pass is claimed.
