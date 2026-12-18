# Stage 105 — `:has()` specificity across relative compounds

## Goal

Verify that specificity for a `:has()` relative selector accumulates contributions from every compound in the relative selector, not only the compound adjacent to the anchor.

## Plan

1. Use a multi-step relative selector with class and type selectors in intermediate compounds and an ID in the trailing compound.
2. Make the trailing ID branch non-matching while keeping the lower-specificity competing declaration applicable.
3. Verify the `:has()` rule wins due to the complete relative selector's specificity.
4. Keep CSS tests in root `css_test.go`.
5. Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

## Changes

- Added `TestCSSHasSpecificityAccumulatesAcrossRelativeSelectorCompounds`.

## Verification

- Pending exact-head GitHub Actions `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows.

