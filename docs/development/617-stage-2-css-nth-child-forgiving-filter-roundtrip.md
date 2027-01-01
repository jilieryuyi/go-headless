# Stage 617 — :nth-child() nested forgiving-filter round-trip

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify that selector normalization and serialization preserve nested forgiving-list recovery inside `:nth-child(An+B of S)`.

## Changes
- Added `TestCSSNthChildNestedForgivingFilterRoundTrip` in root `css_test.go`.
- Used an invalid UTF-8 branch inside nested `:is()` and a valid sibling-filter branch.
- Verified the original stylesheet selector filters siblings correctly.
- Serialized the normalized selector list, reparsed it, and rechecked matching and sibling position.
- Asserted specificity is unchanged and computed style still applies.
- No production-code change was justified; the increment locks down round-trip behavior.

## Files
- `css_test.go` — CSS tests remain colocated.

## Validation
- Test commit: `a8c61aeead5839fdbd8b03da09ed61239986c72b`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- Local Go execution is not available through the GitHub repository interface; no local test success is claimed.
- CI failure or queue delay does not block the next increment.

## Handoff
Continue with the next bounded CSS behavior while exact-head CI runs; revisit validation markers when jobs complete.
