# Stage 1540 — propagate uncatchable VM interruption

## Symptom

Page navigation and evaluation tests using an infinite JavaScript loop timed out after their contexts were canceled.

## Root cause

The VM's `runTryInner` recovered all panics and passed them to `handleThrow`. An uncatchable engine error such as `InterruptedError` is not a JavaScript value, so `exceptionFromValue` returns nil. The outer `runTry` loop interpreted the nil result as an ordinary completed execution and immediately re-entered the same interrupted program counter. The interrupt flag remained set, creating a tight panic/recovery loop that prevented the Runtime owner from publishing the request result.

## Fix

- `js/vm.go`: detect uncatchable engine exceptions using the existing `asUncatchableException` helper and re-panic them from `runTryInner`.
- This lets the existing `Runtime.RunProgram` recovery path return the interruption error to the owner.
- `js/runtime_interrupt_test.go`: add `TestRuntimeInterruptEscapesJavaScriptTryCatch`, asserting that JavaScript cannot catch the interruption, execution returns promptly, and the Runtime can execute a subsequent script.

## Status

- [x] Root cause traced through Runtime owner, VM interrupt, and try-frame recovery.
- [x] Production fix committed.
- [x] Regression test committed in existing JS interruption test file.
- [x] Bugfix log, roadmap, and development plan updated.
- [ ] Focused local tests.
- [ ] Full local Go tests.
- CI intentionally ignored.

## Validation commands

```sh
go test ./js -run '^(TestRuntimeInterruptRunningScriptAndRecover|TestRuntimeInterruptEscapesJavaScriptTryCatch|TestRuntimeInterruptWhileIdleInterruptsNextRun)$' -count=1 -v
go test ./... -run '^(TestPageJavaScriptExecutionHonorsContextCancellation|TestPageEvalMutationBeforeCancellationPersistsAndNotifies)$' -count=1 -v -timeout 10s
go test ./... -count=1 -v -timeout 10s
```

Implementation commits: `3c5ad3ee7a5164903aa2a2588f16927d97cb4593`, `2821e6c77dcb32a18861a430b762e690028b1080`, `7fade6f16560dbf7fc0e982e6378470cd0e036d5`.
