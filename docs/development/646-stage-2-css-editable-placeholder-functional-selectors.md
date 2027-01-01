# Stage 646 — Editable and placeholder states through functional selectors

**Status: COMPLETE**

## Goal

Add end-to-end regression coverage for `:read-only`, `:read-write`, and `:placeholder-shown` inside functional selectors and relative `:has()` queries. Exercise editable, readonly, disabled, filled, and empty input/textarea states.

## Plan

- [x] Add `TestCSSEditableAndPlaceholderFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover editable empty input, readonly input, disabled input, filled input, and empty/filled textarea fixtures.
- [x] Exercise `:is()`, `:where()`, `:not()`, and `:has()`.
- [x] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [x] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/646-stage-2-css-editable-placeholder-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `c2cc906705aa46518f6292e15acfce5f7aa13299`.
- No production change; this stage exercises existing editable and placeholder matching through functional and relative selectors.

## Validation

Exact-head Go and CSS fuzz CI pending.


## Final validation

- [x] `CGO_ENABLED=0 go test ./...` passed on Ubuntu, macOS, and Windows (Go run `50461727862`).
- [x] `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50461727862`).
- [x] All five bounded CSS fuzz steps passed (fuzz run `50461727860`).


## Final validation

- [x] `CGO_ENABLED=0 go test ./...` passed on Ubuntu, macOS, and Windows (Go run `50461727862`).
- [x] `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50461727862`).
- [x] All five bounded CSS fuzz steps passed (fuzz run `50461727860`).
