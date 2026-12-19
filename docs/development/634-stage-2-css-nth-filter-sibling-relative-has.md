# Stage 634 — Sibling-relative :has() inside nth filter lists

**Status: IMPLEMENTED; VALIDATION PENDING**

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
