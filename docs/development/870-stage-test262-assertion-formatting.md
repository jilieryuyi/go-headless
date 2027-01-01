# Stage 870 — Complete Test262 assertion value formatting helpers

**Status: implementation, colocated regressions, and documentation committed; focused/full/race/vet and exact-head CI verification pending.**

## Context

Stage 869 aligned several assertion outcomes, but the built-in `assert.js` subset still omits helper APIs present in the repository's pinned upstream `harness/assert.js`: `assert._isSameValue`, `assert._toString`, and `assert._formatIdentityFreeValue`. Its SameValue failure messages also omit upstream-style value formatting. These gaps make assertion diagnostics and harness helper calls observably incompatible even when pass/fail outcomes agree.

## Scope and acceptance criteria

- [x] Implement `formatIdentityFreeValue` for strings, BigInt, negative zero, numbers, booleans, undefined, and null.
- [x] Implement `formatSimpleValue` with safe `String(value)` conversion and the TypeError fallback to `Object.prototype.toString.call(value)`.
- [x] Expose `assert._formatIdentityFreeValue`, `assert._toString`, and `assert._isSameValue` as in the pinned harness.
- [x] Align `assert.sameValue` and `assert.notSameValue` diagnostics, including the SameValue operation error path.
- [x] Align `assert.compareArray` failure formatting and primitive-argument diagnostics, including Symbol messages.
- [x] Add colocated regressions in `js/test262_assert_test.go` for helper output, signed zero/NaN, Symbol/BigInt formatting, objects with throwing conversion hooks, and assertion failure text.
- [x] Update `js/test262/README.md` with the expanded bounded API and explicit non-compliance boundary.
- [ ] Run focused JS tests, non-CGO full tests, race tests, and vet (not executable in the current GitHub-only editing session). Record exact-head CI independently; CI remains non-blocking.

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


## Implementation and validation record

- Implementation: `3cadc3985ec0178e183dc3d1f92be2306848afe4`.
- Compatibility follow-up preserving the existing `assert.throws` return-value extension: `5ff6750fabf5b436d812ffa8eb45235ffc5bc494`.
- Colocated regressions: `93212efdf7dbba031b46523e4aa39ade01d7bed7`.
- Support-boundary documentation: `b233174400bffdab3ad618c2713b81fc2331bcbb`.
- Exact-head Actions run [50694931955](https://github.com/jilieryuyi/go-headless/actions/runs/50694931955) targets `b233174400bffdab3ad618c2713b81fc2331bcbb`; status is **queued**. Combined status has no completed checks yet.
- No local Go test/race/vet pass is claimed.
