# Stage 642 — CSS form-state pseudo-classes through functional selectors

**Status: PLANNED**

## Goal

Extend end-to-end regression coverage for HTML form-state pseudo-classes when nested in forgiving and negating functional selector lists. Preserve matching semantics, specificity, serialization, and computed-style cascade behavior.

## Plan

- [ ] Add `TestCSSFormStateFunctionalSelectorsAndCascade` to root `css_test.go`.
- [ ] Cover required/optional and enabled/disabled controls through `:is()`, `:where()`, and `:not()`.
- [ ] Assert exact matching sets across required enabled, optional enabled, and disabled controls.
- [ ] Assert functional-pseudo specificity and selector serialization round-trip.
- [ ] Assert computed-style cascade for the functional selectors.
- [ ] Run focused CSS tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` on the implementation head.
- [ ] Inspect Go matrix and CSS fuzz Actions; record failures and continue the next increment without blocking.

## File placement

- `css_test.go` — CSS tests remain colocated in the repository root.
- `docs/development/642-stage-2-css-form-state-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — current progress.

## Validation

Pending implementation and exact-head CI results.
