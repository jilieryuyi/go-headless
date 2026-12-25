# Stage 643 — Form-state pseudos in relative and nth-child filters

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal

Verify that HTML form-state pseudo-classes remain correctly matched when used inside `:has()` relative selectors and `:nth-child(... of ...)` filter lists, including nested `:is()` arguments.

## Plan

- [x] Add `TestCSSFormStatePseudosInHasAndNthFilters` to root `css_test.go`.
- [x] Cover direct-child `:has()` queries for required and disabled controls.
- [x] Cover `:nth-child(... of ...)` filters using direct and nested functional form-state selectors.
- [x] Assert match sets, specificity, selector serialization round-trip, and computed-style cascade.
- [ ] Run focused CSS tests, Go test/vet matrix, and CSS fuzz CI for the exact head.
- [ ] Record CI failures and proceed with the next increment without blocking.

## File placement

- `css_test.go` — colocated CSS tests.
- `docs/development/643-stage-2-css-form-state-relative-and-nth-filters.md` — stage record.
- `docs/development/000-development-plan.md` — cumulative plan.
- `docs/roadmap.md` — roadmap.

## Implementation commit

- Test commit: `327e39513116b89b5baf44a814746f346dd30973`.
- No production change; this stage adds integration coverage for existing relative-selector and nth-filter behavior.

## Validation

Exact-head Go and CSS fuzz CI pending.


## CI correction

- Initial Stage 643 test commit `327e39513116b89b5baf44a814746f346dd30973` exposed an incorrect specificity expectation: `:nth-child()` contributes its own pseudo-class specificity in addition to the maximum specificity of its `of` filter.
- Updated both nth-filter expectations to two class components plus one type component in `e60e810a49368a72ac79e58afadc64cb1d4e8a2f`.
- No production behavior change was required; exact-head rerun pending.


## Corrected-head validation

- [x] Corrected commit `e60e810a49368a72ac79e58afadc64cb1d4e8a2f`: Go tests and `go vet` passed on Ubuntu and macOS.
- [x] Windows Go tests and `go vet` steps passed for the same commit; job cleanup was completing at the last check.
- [ ] CSS relative-selector fuzz workflow remained in progress.


## Validation checkpoint

- [x] Go tests and `go vet` passed on Ubuntu, macOS, and Windows for corrected commit `e60e810a` (run `50461144084`).
- [x] Relative-selector, CSS comment-removal, and custom-property cycle fuzz steps passed in run `50461144025`.
- [ ] CSS declaration-scanner and namespace-at-rule fuzz steps were still running at last check.


## Fuzz validation update

- [x] Relative-selector, CSS comment-removal, custom-property cycle graph, and declaration-scanner fuzz steps passed.
- [ ] Namespace at-rule fuzz step was still running at last check.
