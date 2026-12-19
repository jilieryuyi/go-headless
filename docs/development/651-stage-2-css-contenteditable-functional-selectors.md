# Stage 651 — Contenteditable inheritance through functional selectors

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal

Cover `:read-write` and `:read-only` behavior for inherited `contenteditable` states. Verify invalid values inherit, explicit `contenteditable=false` stops inheritance, `plaintext-only` enables editing, and nested functional/relative selectors preserve those states.

## Plan

- [x] Add `TestCSSContentEditableInheritanceFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover editable roots, inherited descendants, invalid nested values, explicit false boundaries, plaintext-only, and non-editable controls.
- [x] Exercise `:is()`, `:where()`, `:not()`, and relative `:has()` with readonly/readwrite states.
- [x] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/651-stage-2-css-contenteditable-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `e3d17f5bb0829c76a2add646947e56b2df332463`.
- No production change; this stage exercises existing contenteditable inheritance and read-only/read-write matching through functional and relative selectors.

## Validation

Exact-head Go and CSS fuzz CI pending.


## Validation progress

- [x] `CGO_ENABLED=0 go test ./...` passed on Ubuntu, macOS, and Windows (Go run `50463159616`).
- [x] `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50463159616`).
- [ ] Bounded CSS fuzz workflow `50463159627` remained in progress at last check; first two fuzz steps passed.
