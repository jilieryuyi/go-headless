# Stage 647 — Structural child pseudos through functional selectors

**Status: PLANNED**

## Goal

Extend CSS structural pseudo-class regression coverage through `:is()`, `:where()`, `:not()`, and `:has()`. Verify first/last/only-child matching on sibling sets, including a singleton parent, plus specificity, serialization, and cascade.

## Plan

- [ ] Add `TestCSSStructuralChildFunctionalSelectorsAndCascade` to root `css_test.go`.
- [ ] Cover first, middle, last, and only-child elements in separate parent sibling sets.
- [ ] Exercise `:first-child`, `:last-child`, and `:only-child` inside `:is()`, `:where()`, `:not()`, and relative `:has()`.
- [ ] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/647-stage-2-css-structural-child-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Validation

Pending implementation and exact-head CI.
