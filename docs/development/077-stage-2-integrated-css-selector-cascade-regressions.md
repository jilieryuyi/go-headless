# Stage 077 — Integrated CSS selector specificity and cascade regressions

## Goal

Exercise selector matching, specificity, importance, inline declarations, and source order together through the public computed-style API.

## Coverage

Added `TestCSSIntegratedSelectorSpecificityAndCascade` to the existing root `css_test.go`. The fixture combines:
- A selector list with an ID branch and a compound-class branch.
- `:is()` maximum-argument specificity and `:where()` zero specificity.
- Normal and important declarations across multiple style elements.
- Specificity comparison among important declarations, followed by source-order tie breaking.
- Inline `!important` precedence over stylesheet important declarations.

No production change was necessary; this stage adds an integrated regression for the existing cascade implementation.

## Verification

The commit's CI must pass `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows.
