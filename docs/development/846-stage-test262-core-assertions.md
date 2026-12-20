# Stage 846 — Core Test262 assertion helpers

**Status: synchronous core subset implemented and committed; execution verification pending**

## Goal

Add a small, explicit synchronous assertion layer for Test262-style scripts. Assertions must fail loudly on mismatches and must not claim async or complete upstream harness compatibility.

## Scope

- [ ] Inspect existing Runtime value equality, callable invocation, and Error construction APIs.
- [x] Define a project-owned core assertion source with a documented, stable include key.
- [x] Implement callable `assert(condition, message)` and `assert.fail(message)`.
- [x] Implement `assert.sameValue` and `assert.notSameValue` using ECMAScript SameValue semantics (including NaN and signed zero).
- [x] Implement synchronous `assert.throws(expectedError, callback, message)` with constructor/type checking and correct failure when nothing is thrown.
- [x] Implement `assert.compareArray(actual, expected, message)` with length and element SameValue checks.
- [x] Add colocated tests for success and failure paths, NaN, signed zero, thrown and non-thrown callbacks, wrong error constructors, and array mismatches.
- [x] Integrate the core include as an explicit built-in fallback without overriding caller-supplied include source.
- [ ] Document async assertions, modules, agents, and full upstream harness behavior as unsupported until separately implemented.
- [ ] Run focused/full/race/vet checks and inspect exact-head CI; CI remains non-blocking.

## Design constraints

- Keep implementation and tests together in `js/test262_assert.go` and `js/test262_assert_test.go`.
- The built-in source is opt-in through an explicit Test262 include name (initially `assert.js`); other harness files remain caller-supplied.
- Do not silently treat assertion failures as PASS.
- Do not implement `throwsAsync` until Promise job draining and async Test262 scheduling have a validated contract.
- Preserve caller-provided include precedence so pinned upstream harness resources can replace the built-in subset intentionally.

## Implementation boundary

The executor now resolves the built-in `assert.js` only when a test explicitly declares that include. Caller-provided `assert.js` source takes precedence. The project-owned subset provides callable `assert`, `fail`, `sameValue`, `notSameValue`, synchronous `throws`, and `compareArray`. SameValue behavior relies on the engine's `Object.is` implementation. This is not the complete upstream harness; async assertions and other helpers remain unsupported.

## Verification

Colocated success/failure tests were committed. GitHub source edits do not execute Go commands. Focused/full/race/vet validation remains pending until local commands or exact-head CI provide evidence. Queued/failed CI does not block subsequent work.
