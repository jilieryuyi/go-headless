# Stage 613 — Invalid UTF-8 in functional selector lists

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify that invalid UTF-8 in selector identifiers is rejected consistently inside functional pseudo-classes, while preserving the distinction between forgiving and unforgiving selector lists.

## Changes
- Added `TestCSSFunctionalSelectorListsRejectInvalidUTF8AccordingToForgivingMode` in root `css_test.go`.
- Constructed invalid UTF-8 as a byte sequence so the fixture itself remains valid UTF-8 source.
- Verified forgiving `:is()` discards the invalid branch and retains a valid matching branch.
- Verified invalid branches prevent `:has()` and `:not()` from matching under their unforgiving selector-list rules.
- Kept all CSS selector tests together in root `css_test.go`; no production change was made without a demonstrated defect.

## Files
- `css_test.go` — functional selector invalid-UTF-8 regression coverage.

## Validation
- Final test commit: `f1ba7dd98377f8f69545908adc8ad16aabf2380e`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- Local Go execution was not available through the GitHub repository interface; no local test success is claimed.
- CI failures or queue delays do not block Stage 614.

## Handoff
Continue with a separate bounded selector-parser edge case while exact-head CI runs. Revisit this stage's validation markers when its Go and CSS Fuzz runs complete.
