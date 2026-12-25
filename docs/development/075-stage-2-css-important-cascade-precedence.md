# Stage 075 — CSS !important cascade precedence

## Goal

Lock down the cascade ordering between important declarations, inline declarations, specificity, and source order.

## Regression coverage

Added `TestCSSImportantCascadePrecedence` in the existing root `css_test.go`. The test checks that:

- A stylesheet `!important` declaration beats an inline normal declaration.
- An inline `!important` declaration beats a stylesheet `!important` declaration.
- An earlier important declaration beats a later normal declaration.
- Source order chooses the later declaration when importance and specificity are equal.

## Implementation

The current cascade candidate comparison already applies importance before specificity, then source order. The new tests preserve this behavior as an explicit compatibility contract; no production change was necessary.

## Verification

Acceptance requires exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. CI has not yet run for this commit.
