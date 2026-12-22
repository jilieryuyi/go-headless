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
