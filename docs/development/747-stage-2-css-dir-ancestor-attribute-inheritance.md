# Stage 747 — CSS `:dir()` ancestor attribute mutation and inherited descendants

**Status: COMPLETE — exact-test-commit CI passed**

## Context

Stage 746 covers a nested descendant changing its `dir` attribute and the resulting composed selector updates. This stage covers the inverse direction of dependency: mutate an ancestor's `dir` attribute and verify all descendants without their own direction state immediately resolve the new inherited direction.

## Scope and acceptance criteria

- [x] Start with an ancestor `dir=auto` whose first strong character determines RTL; verify descendants inherit RTL.
- [x] Mutate the ancestor to explicit `ltr` and `rtl`, then invalid and missing values; verify descendants resolve inherited direction correctly.
- [x] Restore `dir=auto`, mutate the ancestor's text, and verify descendants follow the recalculated direction.
- [x] Verify descendant `:is()`/`:not()` and ancestor `:has()` composed selectors after each ancestor mutation.
- [ ] Keep tests in root `css_test.go`; change `css.go` only if a test reproduces a mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop subsequent work.

## Implementation plan

1. Archive this plan before modifying tests.
2. Add an ancestor-attribute mutation regression alongside existing `:dir()` composed-selector tests.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [x] Add ancestor-attribute inheritance regression in root `css_test.go` (test commit `ecbf7cf5e2ba64f16f28a077a8bbd9bfadbde7a6`).
- [x] Record exact-head CI outcomes.


## CI

- [x] Go Test/Vet [50495594137](https://github.com/jilieryuyi/go-headless/actions/runs/50495594137) passed on Ubuntu/macOS/Windows.
- [x] CSS fuzz [50495594214](https://github.com/jilieryuyi/go-headless/actions/runs/50495594214) passed.
