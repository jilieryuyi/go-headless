# Stage 648 — Structural type pseudos through functional selectors

**Status: PLANNED**

## Goal

Add regression coverage for `:first-of-type`, `:last-of-type`, and `:only-of-type` inside functional selectors and relative `:has()` queries. Use mixed element sibling lists to distinguish type-based positions from child-based positions.

## Plan

- [ ] Add `TestCSSStructuralTypeFunctionalSelectorsAndCascade` to root `css_test.go`.
- [ ] Cover mixed `p`/`span` siblings and singleton same-type sibling sets.
- [ ] Exercise type-position pseudos through `:is()`, `:where()`, `:not()`, and `:has()`.
- [ ] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/648-stage-2-css-structural-type-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Validation

Pending implementation and exact-head CI.
