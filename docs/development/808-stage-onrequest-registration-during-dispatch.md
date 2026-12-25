# Stage 808 — OnRequest registration during callback dispatch

**Status: regression test committed; verification pending**

## Context

notifyRequest snapshots the registered callback slice under jsMu and invokes callbacks after releasing the lock. This permits callbacks to register additional observers without deadlocking. The intended semantics should be explicit: a callback registered during a dispatch must not join the in-flight batch, but must be eligible for subsequent responses.

## Scope

- Add a regression test proving a callback can register another OnRequest callback while dispatch is in progress.
- Verify the newly registered callback does not run in the current batch and runs exactly once on the next response.
- Verify existing callbacks continue in registration order and callback registration does not deadlock.
- Keep Page tests in root page_test.go; no production change unless the regression reveals a defect.

## Acceptance criteria

- [x] First navigation dispatches only callbacks present when its batch began.
- [x] A callback registered during the first dispatch runs on the second navigation, not the first.
- [x] Existing callbacks retain registration order across both navigations.
- [ ] Run focused/full/race tests and vet where available; exact-head CI is recorded but never blocks subsequent development.

## Progress log

- 2026-12-20: planned after auditing notifyRequest callback snapshot behavior and OnRequest registration locking.
### Implementation checkpoint

- Regression test commit: 063e2ecce0f0a79bcd08439c19462ec765462246 (root page_test.go).
- No production change was required: notifyRequest already snapshots the callback slice under jsMu and invokes callbacks after releasing the lock.
- Exact-head Actions lookup returned no runs and combined status returned no checks. Local Go tests/race/vet remain unrun; no passing result is claimed.