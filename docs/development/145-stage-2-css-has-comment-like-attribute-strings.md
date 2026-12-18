# Stage 145 — CSS `:has()` comment-like delimiters in attribute strings

## Goal

Ensure comment-like text inside quoted CSS attribute values is not interpreted as CSS comments or as selector boundaries.

## Plan

- [x] Cover `/* ... */` and `//` text inside quoted attribute values.
- [x] Include commas, brackets, and parentheses within the same values.
- [x] Exercise nested `:is()` and `:where()` branches.
- [x] Verify cross-platform CI across Ubuntu, macOS, and Windows (run [50244650369](https://github.com/jilieryuyi/go-headless/actions/runs/50244650369); a subsequent commit only formats test indentation).
- [ ] Verify bounded relative-selector Fuzz on current `main` (run [50244725191](https://github.com/jilieryuyi/go-headless/actions/runs/50244725191); in progress).

## Implementation

Added `TestCSSHasCommentDelimitersInsideAttributeStrings` to root `css_test.go` and added the same input to the relative-selector Fuzz seed corpus. The case keeps comment-like markers and punctuation inside quoted attribute values while parsing two top-level relative selector branches.

No production parser code was changed.

## Verification

Cross-platform CI passed for the test content. A follow-up commit only aligned indentation with repository Go formatting conventions. The current-main bounded Fuzz run is still in progress.

## Follow-up

Continue grouping CSS parser regressions and Fuzz seeds in root `css_test.go`. Change parser implementation only when a failing case demonstrates a standards-relevant defect.
