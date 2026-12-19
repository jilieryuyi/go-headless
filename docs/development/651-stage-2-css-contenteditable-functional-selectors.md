# Stage 651 — Contenteditable inheritance through functional selectors

**Status: PLANNED**

## Goal

Cover `:read-write` and `:read-only` behavior for inherited `contenteditable` states. Verify invalid values inherit, explicit `contenteditable=false` stops inheritance, `plaintext-only` enables editing, and nested functional/relative selectors preserve those states.

## Plan

- [ ] Add `TestCSSContentEditableInheritanceFunctionalSelectorsAndCascade` to root `css_test.go`.
- [ ] Cover editable roots, inherited descendants, invalid nested values, explicit false boundaries, plaintext-only, and non-editable controls.
- [ ] Exercise `:is()`, `:where()`, `:not()`, and relative `:has()` with readonly/readwrite states.
- [ ] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/651-stage-2-css-contenteditable-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Validation

Pending implementation and exact-head CI.
