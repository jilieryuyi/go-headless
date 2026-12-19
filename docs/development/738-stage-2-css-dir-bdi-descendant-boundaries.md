# Stage 738 — CSS `:dir(auto)` root `bdi` descendant-boundary matrix

**Status: PLANNED**

## Context

The HTML Standard gives `bdi` default automatic directionality. While the existing suite covers empty/neutral fallback and a nested `bdi` acting as a boundary for another auto-directionality root, it does not exercise the full set of descendant exclusions when the `bdi` itself is the directionality root. This stage locks down that root-versus-descendant distinction and ensures excluded descendant text cannot become the first strong character.

## Scope and acceptance criteria

- [ ] Add a root `bdi` fixture with earlier Latin text inside descendant `script`, `style`, `textarea`, and nested `bdi` elements, followed by Hebrew text; expect RTL.
- [ ] Add valid `dir=ltr`, `dir=rtl`, and `dir=auto` descendant boundaries before Hebrew; their text must not determine the root direction.
- [ ] Verify an invalid descendant `dir` value is not a boundary and its Hebrew text remains eligible.
- [ ] Keep all tests in root `css_test.go`; change `css.go` only if a test reproduces a mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI delays/failures do not stop subsequent work.

## Implementation plan

1. Archive this plan before changing tests.
2. Add focused root-`bdi` selector cases to the existing directionality integration test.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [ ] Add root-`bdi` descendant-boundary matrix.
- [ ] Record exact-head CI outcomes.
