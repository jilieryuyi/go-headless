# Stage 105 — `:has()` specificity across relative compounds

## Goal

Verify that specificity for a `:has()` relative selector accumulates contributions from every compound in the relative selector, not only the compound adjacent to the anchor.

## Plan

1. Use a multi-step relative selector with class and type selectors in intermediate compounds and an ID in the trailing compound.
2. Make the multi-compound relative selector match, then compare it against a later declaration whose specificity would tie if the intermediate compound were incorrectly omitted.
3. Verify the `:has()` rule wins due to the complete relative selector's specificity.
4. Keep CSS tests in root `css_test.go`.
5. Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

## Changes

- Added `TestCSSHasSpecificityAccumulatesAcrossRelativeSelectorCompounds`.
- The initial regression assertion exposed that a non-matching `:has()` argument cannot match the anchor; the test was corrected to use a matching relative selector and a cascade competitor that isolates the intermediate-compound contribution.

## Verification

- Passed exact-head GitHub Actions Run `50212780014`: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` succeeded on Ubuntu, macOS, and Windows (commit `da6daeb4b888fd933ce8366320fdc514df43236b`).

