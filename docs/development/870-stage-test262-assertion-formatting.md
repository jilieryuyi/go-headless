# Stage 870 — Complete Test262 assertion value formatting helpers

**Status: plan archived; implementation and colocated regressions in progress.**

## Context

Stage 869 aligned several assertion outcomes, but the built-in `assert.js` subset still omits helper APIs present in the repository's pinned upstream `harness/assert.js`: `assert._isSameValue`, `assert._toString`, and `assert._formatIdentityFreeValue`. Its SameValue failure messages also omit upstream-style value formatting. These gaps make assertion diagnostics and harness helper calls observably incompatible even when pass/fail outcomes agree.

## Scope and acceptance criteria

- [ ] Implement `formatIdentityFreeValue` for strings, BigInt, negative zero, numbers, booleans, undefined, and null.
- [ ] Implement `formatSimpleValue` with safe `String(value)` conversion and the TypeError fallback to `Object.prototype.toString.call(value)`.
- [ ] Expose `assert._formatIdentityFreeValue`, `assert._toString`, and `assert._isSameValue` as in the pinned harness.
- [ ] Align `assert.sameValue` and `assert.notSameValue` diagnostics, including the SameValue operation error path.
- [ ] Align `assert.compareArray` failure formatting and primitive-argument diagnostics, including Symbol messages.
- [ ] Add colocated regressions in `js/test262_assert_test.go` for helper output, signed zero/NaN, Symbol/BigInt formatting, objects with throwing conversion hooks, and assertion failure text.
- [ ] Update `js/test262/README.md` with the expanded bounded API and explicit non-compliance boundary.
- [ ] Run focused JS tests, non-CGO full tests, race tests, vet, and record exact-head CI independently.

## Files

- `js/test262_assert.go`
- `js/test262_assert_test.go`
- `js/test262/README.md`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Design constraints

- Use the pinned Test262 revision `2d7b22ad527737bf5017469aacffb5fa7ba19c60` as the behavioral reference.
- Keep the project-maintained harness bounded; do not vendor the full upstream harness.
- Preserve caller-provided `assert.js` precedence and raw-test isolation.
- Keep project-specific `throwsValue` and `throwsInstanceOf` extensions.
- Keep tests beside the `js` module implementation.
- CI failures or queueing are evidence, not a gate for subsequent development.
