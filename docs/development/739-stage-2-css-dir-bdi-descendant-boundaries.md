# Stage 739 — CSS `:dir(auto)` root `bdi` descendant-boundary matrix

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz running**

## Context

The HTML Standard gives `bdi` default automatic directionality. While the existing suite covers empty/neutral fallback and a nested `bdi` acting as a boundary for another auto-directionality root, it does not exercise the full set of descendant exclusions when the `bdi` itself is the directionality root. This stage locks down that root-versus-descendant distinction and ensures excluded descendant text cannot become the first strong character.

## Scope and acceptance criteria

- [x] Add a root `bdi` fixture with earlier Latin text inside descendant `script`, `style`, `textarea`, and nested `bdi` elements, followed by Hebrew text; expect RTL.
- [x] Add valid `dir=ltr`, `dir=rtl`, and `dir=auto` descendant boundaries before Hebrew; their text must not determine the root direction.
- [x] Verify an invalid descendant `dir` value is not a boundary and its Hebrew text remains eligible.
- [x] Keep all tests in root `css_test.go`; no production mismatch was reproduced, so `css.go` remains unchanged.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI delays/failures do not stop subsequent work.

## Implementation plan

1. Archive this plan before changing tests.
2. Add focused root-`bdi` selector cases to the existing directionality integration test.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [x] Add root-`bdi` descendant-boundary matrix in `css_test.go` (test commit `9fa6f1603f5b09163770caba25274d4517a365a4`).
- [ ] Record exact-head CI outcomes.


## CI

- [x] Go Test/Vet [50492346435](https://github.com/jilieryuyi/go-headless/actions/runs/50492346435) passed.
- [ ] CSS fuzz [50492346479](https://github.com/jilieryuyi/go-headless/actions/runs/50492346479) running.
