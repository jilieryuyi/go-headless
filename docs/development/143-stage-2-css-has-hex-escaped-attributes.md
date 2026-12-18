# Stage 143 — CSS `:has()` hexadecimal escapes in attribute selectors

## Goal

Verify hexadecimal CSS escapes that encode bracket delimiters in attribute names and punctuation in quoted values. Confirm escape terminator whitespace and six-digit escapes do not corrupt attribute or functional-selector boundary tracking.

## Plan

- [x] Cover hexadecimal escapes in attribute names, including escaped closing and opening brackets.
- [x] Cover six-digit hexadecimal escapes and optional whitespace terminators in quoted values.
- [x] Combine escaped attributes with nested `:is()` and `:where()`.
- [x] Assert malformed quoted and trailing-escape inputs are rejected.
- [x] Verify exact-head regular CI across Ubuntu, macOS, and Windows (run [50243986995](https://github.com/jilieryuyi/go-headless/actions/runs/50243986995)).
- [ ] Verify exact-head bounded relative-selector Fuzz workflow (run [50243986959](https://github.com/jilieryuyi/go-headless/actions/runs/50243986959); still running at the latest check).

## Implementation

Added `TestCSSHasHexEscapesInAttributeNamesAndValues` to root `css_test.go` and added the case to the relative-selector Fuzz seed corpus. The test covers hexadecimal escapes for `]` and `[` in attribute names, six-digit escapes for parentheses in quoted values, and malformed quote/escape boundaries.

The first CI attempt exposed an over-escaped Go raw-string fixture: it represented two literal backslashes rather than the intended single CSS escape. The test and Fuzz seed were corrected to use one CSS backslash, and the malformed trailing-escape fixture was corrected accordingly. No production parser code was changed.

## Verification

The corrected source test is committed on `main`. Cross-platform CI passed; bounded relative-selector Fuzz remains in progress.

## Follow-up

Continue grouping CSS parser regressions and Fuzz seeds in root `css_test.go`. Change parser implementation only when a failing case demonstrates a standards-relevant defect.
