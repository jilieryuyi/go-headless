# Stage 649 — Filtered An+B pseudos inside functional selectors

**Status: COMPLETE**

## Goal

Strengthen integration coverage for filtered `:nth-child(An+B of S)` and `:nth-last-child(An+B of S)` when nested inside outer functional selectors. Verify forward/reverse filtered positions, `:is()`/`:where()`/`:not()` specificity, relative `:has()` matching, serialization, and computed-style cascade.

## Plan

- [x] Add `TestCSSNthOfFilteredPositionsInsideFunctionalSelectors` to root `css_test.go`.
- [x] Use mixed eligible/ineligible siblings to distinguish filtered positions from raw child indices.
- [x] Cover outer `:is()`, `:where()`, `:not()`, and relative `:has()` around filtered forward/reverse nth pseudos.
- [x] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [x] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/649-stage-2-css-filtered-nth-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `7328b17908e1c44000952b81763495929f615070`.
- No production change; this stage extends end-to-end coverage of filtered forward/reverse An+B matching within functional and relative selectors.

## Validation

Exact-head Go and CSS fuzz CI pending.


## Final fuzz validation

- [x] All five bounded CSS fuzz steps passed in run `50462581393`.
