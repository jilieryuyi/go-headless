# Stage 101 — CSS nth-child nested filters and parser fuzz coverage

## Goal

Strengthen the Stage 100 `:nth-child(An+B of S)` implementation around nested functional selectors and malformed selector arguments, while preserving the existing CSS parser test organization.

## Plan

1. Exercise `of` delimiter scanning when selector filters contain nested `:is()` and `:not()` functions and attribute strings.
2. Add focused regressions proving nested commas, parentheses, and the word `of` do not terminate the outer filter clause.
3. Add a fuzz target for delimiter splitting, argument normalization, and selector parsing determinism.
4. Keep all CSS regression and fuzz tests together in root `css_test.go`.
5. Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

## Changes

- Added nested functional-selector tests for `:is()` and `:not()` filters.
- Added `FuzzCSSNthChildOfArgumentDeterminism` with valid, invalid, nested, quoted, escaped, and malformed seeds.
- Checked deterministic outputs from delimiter splitting, An+B argument normalization, and selector parsing.

## Verification

- Passed exact-head GitHub Actions Run `50211987930`: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` succeeded on Ubuntu, macOS, and Windows.

## Scope notes

- This stage adds robustness coverage; it does not expand the supported pseudo-class grammar beyond the existing parser subset.
