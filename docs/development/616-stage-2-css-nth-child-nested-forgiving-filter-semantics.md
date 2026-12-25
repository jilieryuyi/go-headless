# Stage 616 — Nested forgiving selectors in :nth-child() filters

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify selector-list error handling at the `:nth-child(An+B of S)` boundary: the outer `of` list is unforgiving, while nested `:is()` retains its own forgiving-list behavior.

## Changes
- Added `TestCSSNthChildOfFilterPreservesNestedForgivingSelectorSemantics` in root `css_test.go`.
- Constructed invalid UTF-8 from a byte sequence.
- Verified a nested `:is()` drops its invalid branch and filters siblings using the surviving valid branch.
- Asserted the second sibling does not match the first-child formula after filtering.
- Asserted specificity includes the `:nth-child()` pseudo-class and the surviving `:is()` argument.
- Verified a malformed top-level branch directly in the `of` selector list invalidates the entire selector.
- Exercised stylesheet parsing and computed-style application.
- No production change was made; this increment tests the existing nested grammar boundary.

## Files
- `css_test.go` — all CSS tests remain colocated.

## Validation
- Final test commit: `163e3faae8f806305b15cb70f24309f79ea11c99`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- Local Go execution is not available through the GitHub repository interface; no local test success is claimed.
- CI failure or queue delay does not block the next increment.

## Handoff
Proceed with Stage 617 while exact-head CI runs; revisit this stage's validation markers when the Go and CSS Fuzz jobs complete.
