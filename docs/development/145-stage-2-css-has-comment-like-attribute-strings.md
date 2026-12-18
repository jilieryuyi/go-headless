# Stage 145 — CSS `:has()` comment-like delimiters in attribute strings

## Goal

Ensure comment-like text inside quoted CSS attribute values is not interpreted as CSS comments or as selector boundaries.

## Plan and status

- [x] Cover `/* ... */` and `//` text inside quoted attribute values.
- [x] Include commas, brackets, and parentheses within the same values.
- [x] Exercise nested `:is()` and `:where()` branches.
- [x] Verify cross-platform CI across Ubuntu, macOS, and Windows (run [50244650369](https://github.com/jilieryuyi/go-headless/actions/runs/50244650369)).
- [x] Verify bounded relative-selector Fuzz on current `main` (run [50244725191](https://github.com/jilieryuyi/go-headless/actions/runs/50244725191); completed successfully).

## Implementation

Added `TestCSSHasCommentDelimitersInsideAttributeStrings` to root `css_test.go` and added the same input to the relative-selector Fuzz seed corpus. The case keeps comment-like markers and punctuation inside quoted attribute values while parsing two top-level relative selector branches.

No production parser code was changed because the regression fixture passed.

## Verification

- Cross-platform test/vet CI passed on Ubuntu, macOS, and Windows in run [50244650369](https://github.com/jilieryuyi/go-headless/actions/runs/50244650369).
- Bounded relative-selector Fuzz completed successfully in run [50244725191](https://github.com/jilieryuyi/go-headless/actions/runs/50244725191).

## Follow-up

Continue grouping CSS parser regressions and Fuzz seeds in root `css_test.go`. Stage 146 will audit attribute-selector parsing boundaries (empty values, operators, flags, escaped delimiters, and malformed brackets) and add only evidence-backed regression coverage.
