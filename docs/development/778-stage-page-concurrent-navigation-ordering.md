# Stage 778 — Page concurrent navigation commit ordering

**Status: implementation and colocated regression test committed; CI pending**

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
- [x] Add navigation generation tracking and latest-generation commit guard.
- [x] Make URL, HTTP status, and response headers update in the same jsMu critical section as document/runtime/bridge.
- [x] Add deterministic concurrent navigation regression test: block earlier response, commit later response, then release earlier response and verify it cannot overwrite.
- [x] Verify a superseded navigation does not fire OnLoad or OnChange for its uncommitted candidate.
- [x] Review lock ordering: generation assignment uses navMu alone; commit acquires navMu then jsMu; callbacks run after both locks are released.
- [x] Update master development plan and roadmap.
- [ ] Check exact-head Actions; run local tests/vet only if a Go execution environment is available. CI queue/failure must not stop subsequent work.

## Follow-up

Audit stale OnChange delivery after navigation replacement, navigation cancellation while waiting to commit, and concurrent read accessors in a separate bounded increment.


## Commits

- Implementation: 5840f9a3fd335564a2efb78e9c4c04513bb5fd3a.
- Colocated regression test: 3ea4f252b1ca51569c1de74fb37b66a29633bde4.
- Local Go test execution is not available through the current repository connector; no local test result is claimed.
