# Stage 787 — Navigation cancellation and JavaScript runtime interruption races

**Status: plan created; implementation in progress**

## Goals

- [x] Invoke the superseded navigation's CancelFunc outside `navMu` while atomically installing the new generation and cancellation handle under the lock.
- [x] Verify a newer navigation interrupts an older navigation executing a non-terminating script; the existing navigation supersession test covers committing the replacement document.
- [x] Verify cleanup from the older navigation cannot clear the newer navigation's cancellation handle.
- [x] Review `Runtime.Interrupt` / `ClearInterrupt` ordering; `watcherDone` is joined before `ClearInterrupt`, with an explicit invariant comment.
- [x] Add `TestPageSupersedingNavigationInterruptsScriptAndPreservesNewCancelHandle` in root `page_test.go`.
- [x] Update Stage 786 checklist, roadmap, and master development plan (Stage 786 close-out commit 0d75302; Stage 787 roadmap/master commits c0f111a and fed288f).
- [ ] Check exact-head Actions; local Go tests/race/vet are unavailable through the current connector path.

## Concurrency invariants

- `navSeq` and `navCancel` are updated atomically under `navMu`.
- Never invoke cancellation hooks while holding `navMu`.
- A navigation may commit only if its generation is still current and its context is not canceled.
- The Goja interrupt watcher must finish before `ClearInterrupt` and before the Runtime is reused.
- An older navigation's deferred cleanup must never clear a newer generation's cancel handle.


## Commits

- Cancel outside navMu: 20d3769ba3f09f93107c36bd8019d0ee97a75636.
- Superseded script and cancellation-handle regression: c6eadb6e10fa0e3319e583ebf7272342fa6a9ada.
- Goja watcher synchronization invariant: see the JavaScript runtime documentation commit recorded in the commit history.
- Local Go tests/race/vet were not run; no passing result is claimed.
