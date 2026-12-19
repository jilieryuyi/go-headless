# Stage 741 — CSS `:dir()` explicit direction states on `bdi`

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz running**

## Context

The HTML Standard makes a missing or invalid `dir` attribute on `bdi` behave like `auto`, but explicit `dir=auto`, `dir=ltr`, and `dir=rtl` remain distinct author-selected states. Existing tests cover missing/invalid defaults and general explicit directionality on other elements, but do not form a focused `bdi` state matrix.

## Scope and acceptance criteria

- [x] Verify explicit `dir=auto` on `bdi` uses first-strong content direction, including neutral prefixes.
- [x] Verify explicit `dir=ltr` and `dir=rtl` override conflicting content direction.
- [x] Verify ASCII case-insensitive `dir=AUTO` behaves as the Auto state.
- [ ] Keep all regressions in root `css_test.go`; change `css.go` only if a mismatch is reproduced.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop subsequent work.

## Implementation plan

1. Archive this plan before modifying tests.
2. Add a compact explicit-`dir` state matrix to the existing directionality integration fixture.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [x] Add explicit-`dir` `bdi` state cases in root `css_test.go` (test commit `eca876484cb8499ff0e8c168038447170e316e4e`).
- [ ] Record exact-head CI outcomes.


## CI

- [x] Go Test/Vet [50493163764](https://github.com/jilieryuyi/go-headless/actions/runs/50493163764) passed.
- [ ] CSS fuzz [50493163593](https://github.com/jilieryuyi/go-headless/actions/runs/50493163593) running.
