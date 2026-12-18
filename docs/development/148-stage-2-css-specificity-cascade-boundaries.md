# Stage 148 — CSS specificity and cascade boundary audit

## Goal

Audit the consistency of selector specificity calculation and cascade outcomes for supported functional pseudo-classes, nested selector lists, and escaped identifiers. Keep the scope within the selector and computed-style behavior already implemented by this repository.

## Planned work

- [ ] Add direct specificity tuple tests for compound selectors and multi-compound selectors, including lexicographic ID/class/type precedence.
- [ ] Cross-check `:is()`, `:not()`, `:where()`, and `:has()` specificity against their respective argument-list rules, including nested combinations.
- [ ] Verify `:nth-child()` / `:nth-last-child()` `of` filters contribute the maximum valid filter-branch specificity and retain the pseudo-class contribution.
- [ ] Verify escaped punctuation and Unicode identifiers do not alter specificity token boundaries.
- [ ] Add cascade integration tests where matching and non-matching selector-list branches have different specificity, and where equal specificity is resolved by source order.
- [ ] Keep every regression in root `css_test.go`; only change production code when a concrete incorrect specificity or cascade result is reproduced.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Implementation constraints

- Keep CSS selector tests in root `css_test.go`; do not split module tests into separate files.
- Preserve the existing supported selector subset and compatibility documentation.
- Do not expand into unsupported pseudo-elements, origins, layers, or full browser cascade semantics unless existing code explicitly supports them.
- Document every correction and verification result before closing the stage.

## Progress

<badge>PLANNED</badge> Stage 147 is complete. Initial source inspection found specificity and cascade coverage for common functional pseudo-classes; this stage will focus on boundary combinations and testable tuple/cascade invariants before changing production code.
