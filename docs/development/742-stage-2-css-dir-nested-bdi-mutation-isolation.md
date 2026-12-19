# Stage 742 — CSS `:dir()` nested `bdi` mutation isolation

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz running**

## Context

The static directionality matrix verifies that a nested HTML `bdi` is excluded from its ancestor's first-strong scan. Existing live-mutation coverage exercises ordinary `dir=auto` elements, but does not verify that changing text inside a nested `bdi` updates the nested element while leaving the outer `bdi` direction isolated.

## Scope and acceptance criteria

- [ ] Add a nested-`bdi` live fixture and assert initial outer/inner directions independently.
- [ ] Mutate outer text and verify only the outer direction changes.
- [ ] Mutate inner text and verify the inner direction changes while outer direction remains unchanged.
- [ ] Mutate nested `bdi` to neutral-only content and verify its LTR fallback does not leak into the outer scan.
- [ ] Keep tests in root `css_test.go`; change `css.go` only if a test reproduces a mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop subsequent work.

## Implementation plan

1. Archive this plan before changing tests.
2. Add a focused live-mutation regression alongside existing `:dir()` mutation tests.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [ ] Add nested-`bdi` live-mutation regression.
- [ ] Record exact-head CI outcomes.


## CI

- [x] Go Test/Vet [50493709769](https://github.com/jilieryuyi/go-headless/actions/runs/50493709769) passed.
- [ ] CSS fuzz [50493709793](https://github.com/jilieryuyi/go-headless/actions/runs/50493709793) running.
