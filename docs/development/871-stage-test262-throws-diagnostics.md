# Stage 871 — Align Test262 throws assertion diagnostics

**Status: plan archived; implementation pending.**

## Context

Stage 869 aligned the exact-constructor rule for `assert.throws`, and Stage 870 completed value-formatting helpers. The current implementation still emits generic project-specific diagnostics for primitive throws, constructor mismatches, and callbacks that do not throw. The pinned upstream harness distinguishes same-name constructors from different-name constructors and includes the expected constructor name in the no-throw diagnostic.

## Scope and acceptance criteria

- [ ] Match pinned-harness diagnostics for invalid callback/constructor arguments while retaining defensive constructor validation.
- [ ] Distinguish primitive thrown values, different constructor names, and distinct constructors sharing the same name.
- [ ] Include the expected constructor name when no exception is thrown.
- [ ] Preserve exact `thrown.constructor === expectedErrorConstructor` matching.
- [ ] Preserve the project's existing behavior of returning the thrown object on successful `assert.throws`.
- [ ] Add colocated tests in `js/test262_assert_test.go` for each diagnostic branch, custom messages, and same-name constructors.
- [ ] Update the support-boundary docs and run focused/full/race/vet checks; record exact-head CI independently.

## Files

- `js/test262_assert.go`
- `js/test262_assert_test.go`
- `js/test262/README.md`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Design constraints

- Use pinned Test262 revision `2d7b22ad527737bf5017469aacffb5fa7ba19c60` as reference.
- Keep `assert.throwsValue` and `assert.throwsInstanceOf` separate from upstream-style exact-constructor `assert.throws`.
- Preserve caller-provided include precedence and colocated tests.
- CI failure/queueing never blocks the next development increment.
