# Stage 741 — CSS `:dir()` explicit direction states on `bdi`

**Status: PLANNED**

## Context

The HTML Standard makes a missing or invalid `dir` attribute on `bdi` behave like `auto`, but explicit `dir=auto`, `dir=ltr`, and `dir=rtl` remain distinct author-selected states. Existing tests cover missing/invalid defaults and general explicit directionality on other elements, but do not form a focused `bdi` state matrix.

## Scope and acceptance criteria

- [ ] Verify explicit `dir=auto` on `bdi` uses first-strong content direction, including neutral prefixes.
- [ ] Verify explicit `dir=ltr` and `dir=rtl` override conflicting content direction.
- [ ] Verify ASCII case-insensitive `dir=AUTO` behaves as the Auto state.
- [ ] Keep all regressions in root `css_test.go`; change `css.go` only if a mismatch is reproduced.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop subsequent work.

## Implementation plan

1. Archive this plan before modifying tests.
2. Add a compact explicit-`dir` state matrix to the existing directionality integration fixture.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [ ] Add explicit-`dir` `bdi` state cases.
- [ ] Record exact-head CI outcomes.
