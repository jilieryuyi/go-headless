# Stage 1540 — interruption propagation investigation (superseded)

The attempted change to re-panic uncatchable errors directly from `runTryInner` was incorrect and has been reverted.

## Established behavior

`vm.handleThrow` already handles uncatchable engine errors: `exceptionFromValue` returns nil, JavaScript catch frames are skipped, and the error is re-panicked when the VM reaches its outer panic marker. This path is important for nested/wrapped Go callbacks.

## Follow-up correction

- Reverted the direct `asUncatchableException` branch in `runTryInner`.
- Corrected `TestRuntimeInterruptEscapesJavaScriptTryCatch`: its raw JavaScript source now uses actual newlines rather than literal backslash escape sequences.
- Kept the regression in the existing `js/runtime_interrupt_test.go`.

## Status

- [x] Incorrect production change reverted.
- [x] Regression test source corrected.
- [ ] Run focused JS interruption tests locally.
- [ ] Revisit the original Page cancellation timeout; Stage 1540 does not resolve it.
- CI intentionally ignored.

Correction commits: `69ac77dc5558a0fb3282a5a765a347114cbc1771`, `f7f9da5173cf94b814b9b933cc2ed8ab954ad4f7`, `6f2581d2616be955122fe382dee4e2d924a59b9b`.


## Stage 1542 — wrapped interruption propagation

The previous investigation exposed a second path not covered by the original VM panic handling:

1. A Go callback invokes a recursive `Callable`.
2. The nested Runtime call returns an `InterruptedError`.
3. The Go callback returns that error through the host bridge, which represents it as a GoError JavaScript object.
4. `exceptionFromValue` turns that object into a regular `*Exception`.
5. If `handleThrow` only examines the outer Go value, it may treat this as catchable and allow JS `catch` to consume it.
6. The top-level Runtime then misses `leaveAbrupt()`, leaving the interrupt flag set for the next script.

Fix: `handleThrow` now checks `isUncatchableException(ex)` before processing JS try frames. `Exception.Unwrap()` exposes the underlying GoError and its wrapped `InterruptedError`, so the uncatchable error propagates to the top-level Runtime recovery, which clears the interrupt state.

The regression test now uses `time.AfterFunc` to interrupt a synchronous infinite loop, avoiding the previous host callback startup handshake.

Commits: `1d00b6f8368f5ab71d60b43d03a3644cb2565132`, `5fc7a94305461a21b47ad004927a95a5197101e7`.

Validation remains pending; run focused tests for `TestRuntimeInterruptEscapesJavaScriptTryCatch` and `TestInterruptInWrappedFunction2`, then the full suite. CI ignored.


## Stage 1543 — Page context-cancellation audit

The earlier Page cancellation timeout remains open. Code inspection confirms both parser script execution and `Page.Eval` pass their derived contexts into `doForGeneration`. The owner watcher calls `Runtime.Interrupt` on request cancellation and is joined before `ClearInterrupt`; the VM bytecode loop polls the interrupt flag. `runPageJavaScriptValue` intentionally has no independent watcher because that would create a second interrupt/clear race.

This audit does not establish that the complete lifecycle is correct under every interleaving, and no production change is claimed. The next step is to use a fresh focused stack trace to identify whether the hang is in VM execution, owner result publication, navigation cleanup, or post-Eval notification. Avoid speculative changes to interrupt ownership.

- [x] Trace navigation and Eval context propagation.
- [x] Trace owner watcher lifecycle and VM polling.
- [ ] Isolate exact blocking point from fresh test output.
- [ ] Implement targeted fix and regression coverage in existing test files.
- Local test execution pending; CI ignored.


## Stage 1544 — pending Promise jobs survive interruption

A further failure in `TestInterruptInWrappedFunction2` occurred after the interrupt propagation itself was fixed. The test queues a Promise reaction before entering the interrupted loop, then executes another script and expects the queued reaction to run. The remaining error was caused by `Runtime.leaveAbrupt()` assigning `nil` to the whole job queue during top-level interruption recovery.

Changed `leaveAbrupt()` to clear only the interrupt flag. Already-queued jobs survive and can be processed on a subsequent Runtime turn; the interrupted JavaScript execution remains aborted. This avoids conflating execution cancellation with destruction of the Runtime's pending job queue.

Implementation commit: `0aaaf56fe33baf20e70a53c686a4691e67de404d`.

- [x] Preserve uncatchable interruption semantics.
- [x] Clear stale interrupt state.
- [x] Preserve previously queued Promise jobs.
- [ ] Focused JS tests and full local suite.
- CI ignored.


## Stage 1545 — correction: interrupted-turn jobs are discarded

The Stage 1544 queue-retention change introduced a regression. The reported panic originated from the callback deliberately installed by `TestInterruptInWrappedFunction2` to ensure the queued Promise reaction does not run. Retaining the queue allowed that reaction to leak into the next Runtime turn and panic asynchronously.

Restored `r.jobQueue = nil` in `leaveAbrupt()`, while retaining `r.ClearInterrupt()`. The Runtime's documented interruption contract states that jobs queued before an interruption are discarded if the interruption propagates out of the top-level execution. This is required to keep interrupted-turn jobs isolated. The fix for uncatchable interruptions wrapped in GoError remains unchanged.

Stage 1544's job-retention behavior is superseded.

- [x] Discard pending jobs from the interrupted turn.
- [x] Clear stale interruption state.
- [x] Keep wrapped GoError interruption uncatchable.
- [ ] Run focused JS interruption and Promise tests.
- CI ignored.


## Stage 1546 — robust host-error unwrapping

The repeated panic stack points to the Promise callback installed by `TestInterruptInWrappedFunction2`, which must not execute after an uncatchable interruption. The VM's uncatchable check traverses Go error wrappers using `errors.Unwrap`, but `Exception.Unwrap()` previously returned the embedded error only after a JavaScript GoError prototype-chain check. That unnecessary dependency could hide the underlying `InterruptedError` after a host/Callable conversion.

Changed `Exception.Unwrap()` to read the thrown object's `value` property and return it when `Export()` yields a Go `error`. The subsequent `isUncatchableException` check still requires the uncatchable marker, so ordinary Go errors are not promoted to uncatchable exceptions. The interrupted-turn Promise queue cleanup from Stage 1545 remains in place.

Implementation commit: `b14f754d63b425b8321b9edcfa726cc1bc9304ad`.

- [x] Make embedded host errors discoverable without prototype checks.
- [x] Keep ordinary Go errors catchable.
- [x] Preserve top-level interruption cleanup semantics.
- [ ] Run focused tests and full local suite.
- CI ignored.
