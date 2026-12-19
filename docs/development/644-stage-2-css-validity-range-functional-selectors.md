# Stage 644 — CSS validity and range pseudos through functional selectors

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal

Cover HTML constraint-validation and numeric range pseudo-classes inside `:is()`, `:where()`, and `:not()`, including their cascade and specificity behavior.

## Plan

- [x] Add `TestCSSValidityAndRangeFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover valid in-range, invalid out-of-range, and required-empty numeric controls.
- [x] Assert match sets for `:valid`, `:invalid`, `:in-range`, and `:out-of-range` nested in functional pseudos.
- [x] Assert specificity and selector serialization round-trip.
- [x] Assert computed-style cascade for the matching functional selectors.
- [ ] Run exact-head Go tests/vet and CSS fuzz CI; record failures without blocking the next increment.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/644-stage-2-css-validity-range-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `577f5383964f075827ad07d58d2363658bfaa251`.
- No production change; this stage exercises existing form constraint-validation and range matching through functional selector wrappers.

## Validation

Exact-head Go and CSS fuzz CI pending.
