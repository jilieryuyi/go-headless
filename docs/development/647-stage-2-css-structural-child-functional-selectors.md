# Stage 647 — Structural child pseudos through functional selectors

**Status: COMPLETE**

## Goal

Extend CSS structural pseudo-class regression coverage through `:is()`, `:where()`, `:not()`, and `:has()`. Verify first/last/only-child matching on sibling sets, including a singleton parent, plus specificity, serialization, and cascade.

## Plan

- [x] Add `TestCSSStructuralChildFunctionalSelectorsAndCascade` to root `css_test.go`.
- [x] Cover first, middle, last, and only-child elements in separate parent sibling sets.
- [x] Exercise `:first-child`, `:last-child`, and `:only-child` inside `:is()`, `:where()`, `:not()`, and relative `:has()`.
- [x] Assert exact match sets, specificity, serialization round-trip, and computed-style cascade.
- [x] Run focused CSS tests, Go test/vet matrix, and bounded CSS fuzz CI; record failures and continue.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/647-stage-2-css-structural-child-functional-selectors.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `2d00fdbc3ea3d22d7a8defa5f5d106ef81f29e12`.
- No production change; this stage exercises existing structural pseudo-class matching through functional and relative selectors.

## Validation

Exact-head Go and CSS fuzz CI pending.


## CI correction

- Initial test commit `2d00fdbc3ea3d22d7a8defa5f5d106ef81f29e12` failed on all three Go platforms because a singleton element is simultaneously `:first-child` and `:last-child`.
- Corrected the expected match set to include `#only` in `li:is(:first-child, :last-child)` in `af051b67ddf02364e6a33862c07fa6f559a2f043`.
- The failure was in the test expectation; no production selector change was indicated. Corrected-head CI pending.


## Corrected-head validation

- [x] Corrected commit `af051b67ddf02364e6a33862c07fa6f559a2f043` passed `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows (Go run `50461952921`).
- [x] Relative-selector and CSS comment-removal fuzz steps passed (fuzz run `50461952917`).
- [ ] Remaining bounded CSS fuzz steps were still running at last check.


## Final fuzz validation

- [x] All five bounded CSS fuzz steps completed successfully in run `50461952917`.


## Final validation

- [x] Corrected-head `CGO_ENABLED=0 go test ./...` passed on Ubuntu, macOS, and Windows (Go run `50461952921`).
- [x] Corrected-head `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Go run `50461952921`).
- [x] All five bounded CSS fuzz steps passed (fuzz run `50461952917`).
