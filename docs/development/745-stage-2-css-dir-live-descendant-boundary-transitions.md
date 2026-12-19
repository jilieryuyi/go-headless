# Stage 745 — CSS `:dir(auto)` live descendant boundary transitions

**Status: PLANNED**

## Context

Stage 744 verifies static and text-mutation isolation between interleaved `bdi` and `dir=auto` boundaries. This stage checks the boundary rule itself changing live: a descendant with valid `dir=auto`, `dir=ltr`, or `dir=rtl` is excluded from an ancestor's first-strong scan, while a missing or invalid `dir` does not establish that boundary. Attribute changes should immediately affect both the descendant's own direction and the containing element's direction.

## Scope and acceptance criteria

- [ ] Verify a neutral-only outer `bdi` falls back to LTR while nested strong text is inside a valid descendant direction boundary.
- [ ] Change the descendant `dir` to invalid and verify its strong text now contributes to the outer `bdi` scan.
- [ ] Restore a valid `dir` value and verify the outer `bdi` boundary exclusion returns.
- [ ] Repeat the boundary transition for a `dir=auto` container containing a valid nested direction boundary.
- [ ] Keep tests in root `css_test.go`; change `css.go` only if a test reproduces a mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop subsequent work.

## Implementation plan

1. Archive this plan before modifying tests.
2. Add focused live descendant-attribute boundary-transition coverage alongside existing `:dir()` mutation tests.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [ ] Add live descendant boundary-transition regression.
- [ ] Record exact-head CI outcomes.
