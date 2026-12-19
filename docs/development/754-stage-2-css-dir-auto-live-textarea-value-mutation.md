# Stage 754 — CSS `:dir(auto)` live textarea value text mutation

**Status: PLAN ARCHIVED — implementation in progress**

## Context
Stage 752 verifies that a descendant textarea is excluded from an ancestor's automatic directionality scan. Stage 753 covers live input value/type attribute changes. This increment verifies the textarea element's own automatic directionality when its value-bearing text content is edited after parsing, while preserving the ancestor scan boundary.

## Acceptance criteria
- [ ] Parse a textarea with neutral text and `dir=auto`; verify its initial direction defaults to LTR.
- [ ] Change the textarea text node to RTL text; verify the textarea and its descendants match `:dir(rtl)`, while its outer auto-direction ancestor remains unaffected.
- [ ] Change the textarea text node to LTR text; verify the textarea returns to LTR.
- [ ] Change the textarea text node back to RTL and verify composed `:is()`, `:not()`, and ancestor `:has()` matching updates.
- [ ] Verify empty/neutral textarea content falls back to LTR.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add one focused textarea text-node mutation regression.
3. Update master plan and roadmap.
4. Record exact-head CI results when available and continue.

## Progress
- [x] Plan archived before implementation.
- [ ] Add and run textarea text mutation regression.
- [ ] Record exact-head Go Test/Vet and CSS fuzz.
