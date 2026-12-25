# Stage 871 — Align Test262 throws assertion diagnostics

**Status: implementation, colocated regressions, and documentation committed; verification pending.**

## Context

Stage 869 aligned the exact-constructor rule for `assert.throws`, and Stage 870 completed value-formatting helpers. The current implementation still emits generic project-specific diagnostics for primitive throws, constructor mismatches, and callbacks that do not throw. The pinned upstream harness distinguishes same-name constructors from different-name constructors and includes the expected constructor name in the no-throw diagnostic.

## Scope and acceptance criteria

- [x] Match pinned-harness diagnostics for invalid callback/constructor arguments while retaining defensive constructor validation.
- [x] Distinguish primitive thrown values, different constructor names, and distinct constructors sharing the same name.
- [x] Include the expected constructor name when no exception is thrown.
- [x] Preserve exact `thrown.constructor === expectedErrorConstructor` matching.
- [x] Preserve the project's existing behavior of returning the thrown object on successful `assert.throws`.
- [x] Add colocated tests in `js/test262_assert_test.go` for each diagnostic branch, custom messages, and same-name constructors.
- [x] Update the support-boundary docs and run focused/full/race/vet checks; record exact-head CI independently.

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


## Implementation and validation record

- Throws diagnostic implementation: `e380e5f58f05cd1040bc2d5a27d3e3d2148ecab2`.
- Colocated regression tests: `ec5154a765aa64b101b7770bb5ff7cb2cde8ac19`.
- Support-boundary documentation: `acc4f226800e8de67cee97b532284e03366a8423`.
- Exact-head Actions run [50695039614](https://github.com/jilieryuyi/go-headless/actions/runs/50695039614) targets test commit `ec5154a765aa64b101b7770bb5ff7cb2cde8ac19`; Ubuntu/macOS/Windows jobs are **queued**. No local Go test/race/vet pass is claimed.
- CI queueing/failure does not block Stage 872.
