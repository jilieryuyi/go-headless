# Stage 787 — Navigation cancellation and JavaScript runtime interruption races

**Status: plan created; implementation in progress**

## Goals

- [ ] Invoke the superseded navigation's CancelFunc outside `navMu` while atomically installing the new generation and cancellation handle under the lock.
- [ ] Verify a newer navigation interrupts an older navigation executing a non-terminating script and commits the newer document.
- [ ] Verify cleanup from the older navigation cannot clear the newer navigation's cancellation handle.
- [ ] Review `Runtime.Interrupt` / `ClearInterrupt` ordering and ensure the interrupt watcher is joined before clearing the interrupt.
- [ ] Add colocated deterministic/bounded regression tests in root `page_test.go`.
- [ ] Update Stage 786 checklist, roadmap, and master development plan.
- [ ] Check exact-head Actions; local Go tests/race/vet are unavailable through the current connector path.

## Concurrency invariants

- `navSeq` and `navCancel` are updated atomically under `navMu`.
- Never invoke cancellation hooks while holding `navMu`.
- A navigation may commit only if its generation is still current and its context is not canceled.
- The Goja interrupt watcher must finish before `ClearInterrupt` and before the Runtime is reused.
- An older navigation's deferred cleanup must never clear a newer generation's cancel handle.
