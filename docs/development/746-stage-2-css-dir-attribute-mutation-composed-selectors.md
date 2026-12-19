# Stage 746 — CSS `:dir()` attribute mutation and composed selector freshness

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz running**

## Context

Stage 745 verifies that changing descendant `dir` values updates the first-strong scan boundaries. Existing composed-selector coverage exercises text mutations, but does not combine live `dir` attribute transitions with inherited directionality and selector composition. This stage closes that gap.

## Scope and acceptance criteria

- [x] Change a nested descendant's `dir` between valid, invalid, and missing states and verify its parent's automatic direction and the descendant's inherited direction.
- [x] Verify `:is()` and `:not()` immediately reflect each state transition.
- [x] Verify `:has()` and filtered `:nth-child(... of ...)` immediately reflect each state transition.
- [ ] Include a second sibling so filtered positional matching is sensitive to the current `:dir()` result.
- [ ] Keep tests in root `css_test.go`; change `css.go` only if a test reproduces a mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failures/delays do not stop subsequent work.

## Implementation plan

1. Archive this plan before modifying tests.
2. Add a focused attribute-mutation regression next to existing composed-selector mutation tests.
3. Run exact-test-commit Go Test/Vet and CSS fuzz; update this record, master plan, and roadmap.

## Progress

- [x] Plan archived before implementation.
- [x] Add composed-selector attribute-mutation regression in root `css_test.go` (test commit `4dcf985eab7b0957a9f8d2c0114529d0af5a2621`).
- [ ] Record exact-head CI outcomes.


## CI

- [x] Go Test/Vet [50495378121](https://github.com/jilieryuyi/go-headless/actions/runs/50495378121) passed.
- [ ] CSS fuzz [50495378139](https://github.com/jilieryuyi/go-headless/actions/runs/50495378139) running.
