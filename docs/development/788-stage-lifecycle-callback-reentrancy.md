# Stage 788 — Lifecycle callback reentrancy and stale event suppression

**Status: plan created; implementation in progress**

## Goals

- [ ] Add a regression test where an OnRequest callback synchronously starts a replacement navigation; stale callbacks must stop and the old candidate must not commit.
- [ ] Add a regression test where an OnChange callback synchronously navigates; the replaced document must not receive OnLoad.
- [ ] Add a regression test where an OnLoad callback synchronously navigates; remaining callbacks for the replaced document must stop.
- [ ] Verify callback invocation remains outside navMu and jsMu.
- [ ] Update Stage 787 checklist, roadmap, and master plan.
- [ ] Check exact-head Actions; local Go tests/race/vet remain unavailable through the current connector path.

## Invariants

- A callback may synchronously call Page.Navigate without deadlocking.
- Navigation replacement invalidates subsequent callback dispatch for the old generation/document.
- Old navigation candidates must never commit after callback-triggered replacement.
- Callback ordering and document identity remain explicit and tested.
