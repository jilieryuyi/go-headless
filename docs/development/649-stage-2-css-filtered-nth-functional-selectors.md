# Stage 649 — Filtered An+B pseudos inside functional selectors

**Status: PLANNED**

## Goal

Strengthen integration coverage for filtered `:nth-child(An+B of S)` and `:nth-last-child(An+B of S)` when nested inside outer functional selectors. Verify forward/reverse filtered positions, `:is()`/`:where()`/`:not()` specificity, relative `:has()` matching, serialization, and computed-style cascade.

## Plan

- [ ] Add `TestCSSNthOfFilteredPositionsInsideFunctionalSelectors` to root `css_test.go`.
- [ ] Use mixed eligible/ineligible siblings to distinguish filtered positions from raw child indices.
- [ ] Cover outer `:is()`, `:where()`, `:not()`, and relative `:has()` around filtered forward/reverse nth pseudos.
- [ ] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/649-stage-2-css-filtered-nth-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Validation

Pending implementation and exact-head CI.
