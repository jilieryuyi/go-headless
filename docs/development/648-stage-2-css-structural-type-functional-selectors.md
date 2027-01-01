# Stage 648 — Structural type pseudos through functional selectors

**Status: COMPLETE**

## Goal

Add regression coverage for `:first-of-type`, `:last-of-type`, and `:only-of-type` inside functional selectors and relative `:has()` queries. Use mixed element sibling lists to distinguish type-based positions from child-based positions.

## Plan

- [x] Add `TestCSSStructuralTypeFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover mixed `p`/`span` siblings and singleton same-type sibling sets.
- [x] Exercise type-position pseudos through `:is()`, `:where()`, `:not()`, and `:has()`.
- [x] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [x] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/648-stage-2-css-structural-type-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `265b7032c4634d2dd55118bc80644296e5cfab90`.
- No production change; this stage exercises existing type-position pseudo-class matching through functional and relative selectors.

## Validation

Exact-head Go and CSS fuzz CI pending.


## Validation progress

- [x] `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50462061074`).
- [ ] Bounded CSS fuzz workflow `50462061091` remained in progress at last check.


## Final validation

- [x] `CGO_ENABLED=0 go test ./...` passed on Ubuntu, macOS, and Windows (Go run `50462061074`).
- [x] `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50462061074`).
- [x] All five bounded CSS fuzz steps passed (fuzz run `50462061091`).
