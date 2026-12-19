# Stage 646 — Editable and placeholder states through functional selectors

**Status: PLANNED**

## Goal

Add end-to-end regression coverage for `:read-only`, `:read-write`, and `:placeholder-shown` inside functional selectors and relative `:has()` queries. Exercise editable, readonly, disabled, filled, and empty input/textarea states.

## Plan

- [ ] Add `TestCSSEditableAndPlaceholderFunctionalSelectorsAndCascade` to root `css_test.go`.
- [ ] Cover editable empty input, readonly input, disabled input, filled input, and empty/filled textarea fixtures.
- [ ] Exercise `:is()`, `:where()`, `:not()`, and `:has()`.
- [ ] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/646-stage-2-css-editable-placeholder-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Validation

Pending implementation and exact-head CI.
