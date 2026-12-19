# Stage 788 — Lifecycle callback reentrancy and stale event suppression

**Status: plan created; implementation in progress**

## Goals

- [x] Add `TestPageOnRequestCallbackNavigationStopsStaleDispatch`; a callback-triggered replacement wins and the old candidate does not commit.
- [x] Add `TestPageOnChangeCallbackNavigationSuppressesStaleOnLoad`; the replaced document receives no OnLoad.
- [x] Add `TestPageOnLoadCallbackNavigationStopsStaleCallbackBatch`; remaining old-document callbacks stop.
- [x] Reviewed dispatchers: callbacks are invoked after releasing navMu/jsMu; each subsequent callback checks generation or active document.
- [x] Update Stage 787 checklist, roadmap, and master plan.
- [ ] Check exact-head Actions; local Go tests/race/vet remain unavailable through the current connector path.

## Invariants

- A callback may synchronously call Page.Navigate without deadlocking.
- Navigation replacement invalidates subsequent callback dispatch for the old generation/document.
- Old navigation candidates must never commit after callback-triggered replacement.
- Callback ordering and document identity remain explicit and tested.


## Commits

- Plan: 99b2c594d3ab824553dfba1fcd46d11aa890c613.
- Regression tests: d48ebecf88cd5d9f1cddbbc29a2e362ddc9b389c.
- Local Go tests/race/vet were not run; no passing result is claimed.
