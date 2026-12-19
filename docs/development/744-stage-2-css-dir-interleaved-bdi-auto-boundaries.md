# Stage 744 — CSS `:dir(auto)` interleaved `bdi` and auto-container boundaries

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz running**

## Context

Stages 742–743 cover nested `bdi` text and attribute mutations. The directionality scanner also treats valid descendant `dir=auto` elements as independent boundaries. Add cross-type coverage where a `bdi` contains a `dir=auto` container and where a `dir=auto` container contains a `bdi`, proving neither boundary type leaks text into the other's first-strong scan.

## Scope and acceptance criteria

- [x] Verify an outer `bdi` skips a nested `dir=auto` container while that container resolves its own direction.
- [x] Verify changing text inside the nested auto container does not change the outer `bdi` direction.
- [x] Verify a `dir=auto` container skips a nested `bdi` while that `bdi` resolves its own direction.
- [x] Verify changing text inside the nested `bdi` does not change the outer auto container direction.
- [x] Verify direct text outside each nested boundary still controls the containing element's direction.
- [ ] Keep tests in root `css_test.go`; change `css.go` only if a test reproduces a mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop subsequent work.

## Implementation plan

1. Archive this plan before modifying tests.
2. Add a focused cross-type boundary mutation regression next to existing `:dir()` mutation tests.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [x] Add interleaved-boundary mutation regression in root `css_test.go` (test commit `f6eebaf82a873138dbae5088fa537b95e66a4b8f`).
- [ ] Record exact-head CI outcomes.


## CI

- [x] Go Test/Vet [50494491051](https://github.com/jilieryuyi/go-headless/actions/runs/50494491051) passed.
- [ ] CSS fuzz [50494491073](https://github.com/jilieryuyi/go-headless/actions/runs/50494491073) running.
