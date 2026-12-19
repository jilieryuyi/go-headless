# Stage 645 — Checked, default, and indeterminate state functional selectors

**Status: PLANNED**

## Goal

Add integration regression coverage for checkedness, default form-control state, and indeterminate state when combined through functional pseudo-classes. Exercise both direct controls and ancestor-relative matching, and verify cascade/specificity/serialization.

## Plan

- [ ] Add `TestCSSCheckedDefaultIndeterminateFunctionalSelectorsAndCascade` to root `css_test.go`.
- [ ] Cover checked checkbox/radio and selected default option controls.
- [ ] Cover indeterminate progress and radio-group states plus negative controls.
- [ ] Exercise `:is()`, `:where()`, `:not()`, and `:has()` combinations.
- [ ] Assert exact match sets, functional-selector specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue the next increment.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/645-stage-2-css-checked-default-indeterminate-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Validation

Pending implementation and exact-head CI.
