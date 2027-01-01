# Stage 102 — CSS nth-child filter-list specificity edge cases

## Goal

Verify that `:nth-child(An+B of S)` specificity uses the maximum specificity of the entire filter selector list, including branches that do not match the current element and nested `:is()` lists.

## Plan

1. Add a cascade regression where a non-matching ID branch raises the filter-list maximum above a competing two-class selector.
2. Repeat the regression with the ID branch nested inside `:is()`.
3. Keep all CSS tests in root `css_test.go`.
4. Verify exact-head tests and vet on all three CI platforms.

## Changes

- Added `TestCSSNthChildOfSpecificityUsesMaximumNestedFilterBranch`.
- Added `TestCSSNthChildOfSpecificityIncludesNestedIsMaximum`.
- Both tests assert that the non-matching `#never` branch still contributes to the selector-list maximum specificity as required.

## Verification

- Passed exact-head GitHub Actions Run `50212124521`: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` succeeded on Ubuntu, macOS, and Windows.

