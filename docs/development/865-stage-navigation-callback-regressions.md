# Stage 865 — Repair navigation callback and cancellation regressions

**Status: planned; implementation not started**

## Context

Exact-head CI for the Stage 859 CSS follow-up failed on all three operating systems before vet. The root package exposed three independent navigation issues:
- root navigation URLs can carry an empty URL.Path to OnRequest observers even though the HTTP request targets `/`;
- the cancellation regression test incorrectly expects Page.Document() to be nil, although NewPage() intentionally installs an initial empty document;
- a reentrant OnLoad test uses sync.Once around a synchronous navigation callback, causing same-goroutine reentry into Once.Do and deadlock.

The JS and its subpackages passed in the same run.

## Goals and acceptance criteria

- [x] Archive this plan and register it in the master plan and roadmap before implementation.
- [ ] Normalize an empty request URL path to `/` in the observer's cloned request snapshot without mutating the transport request.
- [ ] Correct the cancellation test to assert the original initial Document remains uncommitted/replaced, not that it is nil.
- [ ] Replace the reentrant OnLoad test's sync.Once guard with a state flag set before starting the nested navigation.
- [ ] Keep callback dispatch semantics unchanged: stale callbacks stop after a replacement navigation commits.
- [ ] Add/retain focused root-package regressions adjacent to page.go.
- [ ] Update Stage 859 status and record the CI evidence accurately.
- [ ] Run focused root tests and exact-head cross-platform CI; failures remain non-blocking.

## Constraints

- Do not change the initial empty Document contract of NewPage().
- Do not invoke callbacks while holding Page state locks.
- Do not mutate the original http.Request or transport-owned URL to format observer snapshots.
- Keep callback reentrancy synchronous and supported.

## Implementation outline

1. Archive this plan and register it.
2. Inspect request snapshot cloning and normalize only the cloned observer URL.
3. Fix the two invalid/flawed test assumptions.
4. Update the Stage 859 plan, master plan, and roadmap.
5. Trigger CI, inspect all three platform results, and continue development regardless.
