# Stage 645 — Checked, default, and indeterminate state functional selectors

**Status: COMPLETE**

## Goal

Add integration regression coverage for checkedness, default form-control state, and indeterminate state when combined through functional pseudo-classes. Exercise both direct controls and ancestor-relative matching, and verify cascade/specificity/serialization.

## Plan

- [x] Add `TestCSSCheckedDefaultIndeterminateFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover checked checkbox/radio and selected default option controls.
- [x] Cover indeterminate progress and radio-group states plus negative controls.
- [x] Exercise `:is()`, `:where()`, `:not()`, and `:has()` combinations.
- [x] Assert exact match sets, functional-selector specificity, serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue the next increment.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/645-stage-2-css-checked-default-indeterminate-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `4a3b09221cb004d1786ef5d35f65eda4094205a4`.
- No production change; this stage exercises existing checked/default/indeterminate matching through functional and relative selectors.

## Validation

Exact-head Go and CSS fuzz CI pending.


## Final validation

- [x] `CGO_ENABLED=0 go test ./...` passed on Ubuntu, macOS, and Windows (Go run `50461624966`).
- [x] `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50461624966`).
- [x] All five bounded CSS fuzz steps passed (fuzz run `50461625025`).


## Final validation

- [x] `CGO_ENABLED=0 go test ./...` passed on Ubuntu, macOS, and Windows (Go run `50461624966`).
- [x] `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50461624966`).
- [x] All five bounded CSS fuzz steps passed (fuzz run `50461625025`).
