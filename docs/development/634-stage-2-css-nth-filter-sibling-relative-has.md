# Stage 634 — Sibling-relative :has() inside nth filter lists

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

## Goal
Verify relative sibling combinators inside `:has()` continue to work when the `:has()` selector is itself part of an nth-child `of` filter list.

## Plan
- [x] Added `TestCSSNthOfFilterSupportsSiblingRelativeHas` in root `css_test.go`.
- [x] Covered adjacent-sibling (`+`) and general-sibling (`~`) relative selectors.
- [x] Verified forward and reverse filtered indices over candidates matching nested sibling-relative `:has()`.
- [x] Asserted target selection, specificity, selector round-trip, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 635.

## Implementation
- Test commits: `1e9aad84dce035038543d935eb264c0641a8c35f` and `4bbe31a928f8e3b2510d72eb23c05c4b8aeff00e` (assertion refinement).
- No production change was required; the current relative-selector matcher supports sibling combinators in nested nth filters.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## Validation update

- Go test and `go vet` passed on Ubuntu, Windows, and macOS in cumulative commit `52b3842b1a58f7f0b56df3103ded3171b196b249`; this commit includes this stage's tests and subsequent CSS test additions through Stage 634.
- CSS relative-selector fuzz workflow for that commit was still running at the last status check; no pass is claimed yet.
