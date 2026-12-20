# Stage 833 — JavaScript Runtime interruption and recovery

**Status: regression tests committed; local execution and CI verification pending**

## Goal

Specify and test the local engine's interruption contract before layering browser execution budgets on top. The tests target the existing Goja-compatible Runtime API and do not change its behavior.

## Source findings

- `Runtime.Interrupt(v)` is designed to be called while JavaScript is executing; the corresponding Go Run* call returns an `*InterruptedError` carrying the supplied value.
- Interrupt does not preempt native Go functions or built-ins.
- If interruption reaches the top-level boundary, the engine's `leaveAbrupt` clears queued Promise jobs and resets the interrupt flag.
- If Interrupt is called while the Runtime is idle, the next Run* call is interrupted; callers must coordinate ClearInterrupt carefully when using that lower-level API directly.

## Work items

- [x] Confirm Interrupt/ClearInterrupt behavior and top-level abrupt-exit cleanup in engine source.
- [x] Add deterministic in-flight interruption coverage using a Go callback handshake before an infinite JS loop.
- [ ] Assert the returned error is InterruptedError and preserves the interruption value.
- [x] Assert the Runtime can execute a fresh script after top-level interruption.
- [x] Cover an interrupt requested while idle and verify the next Run* call consumes it.
- [ ] Run focused JS tests, full CGO-disabled tests, race tests, and vet; record exact-head Actions independently.

## Constraints

- Keep tests in `js/runtime_interrupt_test.go`, beside engine source.
- Never access the Runtime concurrently except for the documented Interrupt call while JavaScript is running.
- Use bounded waits so a regression cannot hang the test process.
- Do not claim Interrupt cancels a blocked native Go callback.
- Do not introduce a Page-level timeout API in this stage.

## Acceptance

Tests prove interruption delivery, error payload preservation, and post-interruption execution recovery without weakening the single-owner Runtime rule.
