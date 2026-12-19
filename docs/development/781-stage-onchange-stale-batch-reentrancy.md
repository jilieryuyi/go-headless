# Stage 781 — Stop stale OnChange callback batches after reentrant navigation

**Status: implementation and colocated regression test committed; CI pending**

## Problem

notifyChange checks that the source Document is active and snapshots callbacks under jsMu, but then invokes the entire snapshot without rechecking. If an early OnChange callback synchronously navigates, later callbacks in that same batch still receive the replaced Document.

## Design

- Keep callback snapshotting under jsMu and callback execution outside the lock.
- Recheck active Document identity before each callback, stopping the batch after replacement.
- Add a colocated regression test where the first OnChange callback navigates and the second callback must not receive the stale event.
- Preserve normal fan-out when callbacks do not replace the active document.

## Progress

- [x] Inspect notifyChange callback fan-out and confirm reentrant navigation can stale the remaining batch.
- [x] Add active-document recheck before each OnChange callback; stop the batch after replacement.
- [x] Add TestPageOnChangeNavigationStopsStaleCallbackBatch in root page_test.go.
- [x] Update master plan and roadmap.
- [ ] Check Actions; no local Go execution is available through the current connector path. CI does not block continued development.


## Commits

- Implementation: 32e6abdc6b7a1b751b39fa59723fd06018b005a5.
- Colocated regression test: bc747e5862df9f1d85d6837fc0638658e2dafb1b.
- Local Go tests/race/vet were not run; no passing result is claimed.
