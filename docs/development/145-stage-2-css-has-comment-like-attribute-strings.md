# Stage 145 — CSS `:has()` comment-like delimiters in attribute strings

## Goal

Ensure comment-like text inside quoted CSS attribute values is not interpreted as CSS comments or as selector boundaries.

## Plan

- [x] Cover `/* ... */` and `//` text inside quoted attribute values.
- [x] Include commas, brackets, and parentheses within the same values.
- [x] Exercise nested `:is()` and `:where()` branches.
- [ ] Verify exact-head regular CI across Ubuntu, macOS, and Windows.
- [ ] Verify exact-head bounded relative-selector Fuzz workflow.

## Implementation

Added `TestCSSHasCommentDelimitersInsideAttributeStrings` to root `css_test.go` and added the same input to the relative-selector Fuzz seed corpus. The case keeps comment-like markers and punctuation inside quoted attribute values while parsing two top-level relative selector branches.

No production parser code was changed.

## Verification

Exact-head CI and bounded Fuzz results are pending.

## Follow-up

Continue grouping CSS parser regressions and Fuzz seeds in root `css_test.go`. Change parser implementation only when a failing case demonstrates a standards-relevant defect.
