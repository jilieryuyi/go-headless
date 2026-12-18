# Stage 100 — CSS :nth-child(An+B of S) selector filtering

## Goal

Support the optional selector-list filter in :nth-child() and :nth-last-child() so sibling positions are counted only among elements matching the filter.

## Plan

1. Parse the top-level `of` delimiter without confusing nested functions, attribute selectors, strings, or escapes.
2. Parse the filter as an unforgiving selector list and serialize it into the normalized selector.
3. Count only matching element siblings for forward and reverse positions.
4. Include the maximum specificity of the filter selector list in addition to the pseudo-class specificity.
5. Keep all CSS regressions in root `css_test.go` and verify the exact commit on Ubuntu, macOS, and Windows.

## Changes

- Added top-level `of` clause splitting and normalization for An+B arguments.
- Added filtered sibling counting for `:nth-child()` and `:nth-last-child()`.
- Added selector-list specificity contributions for both pseudo-classes.
- Explicitly reject `of` clauses on `:nth-of-type()` and `:nth-last-of-type()`, whose supported grammar does not include this clause.
- Added coverage for selector lists, complex selectors, reverse indexing, specificity, invalid arguments, and `of` text nested in an attribute value.

## Verification

- Pending exact-head GitHub Actions `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows.

## Scope notes

- The filter selector list is parsed using the existing unforgiving selector-list parser.
- This stage extends only the currently modeled selector subset; it does not claim complete Selectors Level 4 conformance.
