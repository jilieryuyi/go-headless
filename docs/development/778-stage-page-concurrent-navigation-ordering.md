# Stage 778 — Page concurrent navigation commit ordering

**Status: plan created; implementation in progress**

## Problem

Concurrent Navigate calls independently fetch, parse, and execute scripts before taking Page.jsMu for the final commit. A slower navigation that started earlier can finish later and overwrite a newer navigation. The document/runtime/bridge commit is protected, but navigation intent is not ordered.

## Design

- Assign a monotonically increasing navigation generation when a valid navigation begins.
- A candidate navigation may commit only if its generation is still the latest generation.
- Protect generation assignment and commit validation with a dedicated navigation mutex; use the lock order navigation mutex then jsMu at commit.
- Commit document, runtime, bridge, URL, status, and response headers together while jsMu is held.
- Release locks before OnChange and OnLoad callbacks. A superseded navigation returns a stable descriptive error and must not mutate the committed page.
- Keep regression tests next to Page in root page_test.go.

## Progress

- [x] Inspect Page.Navigate and identify out-of-order concurrent commit risk.
- [ ] Add navigation generation tracking and latest-generation commit guard.
- [ ] Make all committed navigation metadata update in the same critical section as document/runtime/bridge.
- [ ] Add deterministic concurrent navigation regression test: block earlier response, commit later response, then release earlier response and verify it cannot overwrite.
- [ ] Add test that a superseded navigation does not fire OnLoad or OnChange for its uncommitted candidate.
- [ ] Review lock ordering and callback reentrancy.
- [ ] Update master development plan and roadmap.
- [ ] Check exact-head Actions; run local tests/vet only if a Go execution environment is available. CI queue/failure must not stop subsequent work.

## Follow-up

Audit stale OnChange delivery after navigation replacement, navigation cancellation while waiting to commit, and concurrent read accessors in a separate bounded increment.
