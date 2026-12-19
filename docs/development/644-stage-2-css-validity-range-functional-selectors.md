# Stage 644 — CSS validity and range pseudos through functional selectors

**Status: PLANNED**

## Goal

Cover HTML constraint-validation and numeric range pseudo-classes inside `:is()`, `:where()`, and `:not()`, including their cascade and specificity behavior.

## Plan

- [ ] Add `TestCSSValidityAndRangeFunctionalSelectorsAndCascade` to root `css_test.go`.
- [ ] Cover valid in-range, invalid out-of-range, and required-empty numeric controls.
- [ ] Assert match sets for `:valid`, `:invalid`, `:in-range`, and `:out-of-range` nested in functional pseudos.
- [ ] Assert specificity and selector serialization round-trip.
- [ ] Assert computed-style cascade for the matching functional selectors.
- [ ] Run exact-head Go tests/vet and CSS fuzz CI; record failures without blocking the next increment.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/644-stage-2-css-validity-range-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Validation

Pending implementation and exact-head CI.
