# Stage 104 — `:has()` relative-selector specificity

## Goal

Lock down specificity calculation for relative selector lists passed to `:has()`, including maximum branches that do not match and nested `:is()` / `:where()` behavior.

## Plan

1. Test that the maximum specificity across relative selector-list branches contributes, even when the highest-specificity branch does not match.
2. Test that nested `:is()` contributes its maximum argument specificity inside `:has()`.
3. Test that nested `:where()` contributes zero specificity while its argument can still match.
4. Keep CSS tests together in root `css_test.go`.
5. Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

## Changes

- Added `TestCSSHasSpecificityUsesMaximumRelativeSelectorBranch`.
- Added `TestCSSHasSpecificityIncludesNestedIsAndExcludesWhere`.

## Verification

- Passed exact-head GitHub Actions Run `50212513729`: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` succeeded on Ubuntu, macOS, and Windows.

