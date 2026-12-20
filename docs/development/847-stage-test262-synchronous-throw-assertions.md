# Stage 847 — Test262 synchronous throw assertion compatibility

**Status: synchronous implementation and documentation committed; Go/CI verification pending**

## Goal

Extend the project-maintained synchronous `assert.js` subset with commonly used Test262 throw assertions and lock down the existing `assert.throws` behavior. Preserve the explicit, bounded harness boundary.

## Scope and acceptance criteria

- [x] Inspect the current assertion include, executor include precedence, Runtime exception model, and colocated tests.
- [x] Archive this plan before implementation and link it from the master plan and roadmap.
- [x] Add `assert.throwsValue(expectedValue, callback, message)`, comparing the exact thrown value with SameValue semantics.
- [x] Add `assert.throwsInstanceOf(callback, expectedError, message)` for callback-first instance checks.
- [x] Strengthen `assert.throws` coverage for returned thrown values, subclass instances, primitive thrown values, and callbacks that return normally.
- [x] Cover failure paths for wrong thrown values, wrong instance types, missing throws, and invalid arguments.
- [x] Preserve caller-supplied `assert.js` precedence and explicit include opt-in.
- [x] Keep implementation and tests colocated in `js/test262_assert.go` and `js/test262_assert_test.go`.
- [x] Update Test262 support documentation to enumerate the implemented synchronous subset and clearly exclude async/full upstream compatibility.
- [ ] Run focused/full/race/vet checks where execution is available; inspect exact-head CI separately. CI does not block subsequent work.

## Design constraints

- Use ECMAScript `Object.is` for thrown-value equality, preserving NaN and signed-zero distinctions.
- Keep `throwsInstanceOf(callback, expectedError, message)` callback-first; keep `throws(expectedError, callback, message)` constructor-first.
- Do not add `throwsAsync`, Promise scheduling changes, implicit harness downloads, or unsupported upstream helpers in this stage.
- A thrown primitive is valid for `throwsValue`; `throws` and `throwsInstanceOf` remain constructor/instance assertions.
- Do not convert assertion failures into PASS or broaden the executor's supported Test262 flags.

## Verification record

GitHub source edits do not execute Go commands. Record actual command and exact-head CI outcomes after implementation; queued, failed, or absent CI is not a validation pass.
