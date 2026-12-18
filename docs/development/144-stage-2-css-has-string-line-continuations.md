# Stage 144 — CSS `:has()` escaped line continuations in attribute strings

## Goal

Verify escaped newline continuations in quoted CSS attribute values do not terminate strings or disrupt bracket, comma, and functional-selector boundary tracking.

## Plan

- [x] Cover escaped LF line continuation inside a double-quoted attribute value.
- [x] Cover escaped CRLF line continuation inside a single-quoted attribute value.
- [x] Combine continued strings with commas, brackets, and parentheses inside nested functional selectors.
- [x] Assert unescaped LF and CRLF in quoted attribute values are rejected.
- [x] Verify exact-head regular CI across Ubuntu, macOS, and Windows (run [50244394727](https://github.com/jilieryuyi/go-headless/actions/runs/50244394727)).
- [x] Verify exact-head bounded relative-selector Fuzz workflow (run [50244394800](https://github.com/jilieryuyi/go-headless/actions/runs/50244394800)).

## Implementation

Added `TestCSSHasEscapedStringLineContinuations` to root `css_test.go` and added the same LF/CRLF cases to the relative-selector Fuzz seed corpus. The regression keeps commas, brackets, and parentheses inside the continued quoted strings and checks rejection of unescaped line breaks.

An initial negative assertion placed malformed attributes inside forgiving `:is()`/`:where()` selector lists, where invalid branches may be discarded while the function remains valid. The rejection checks were corrected to test the malformed attribute selectors directly, isolating string-token validation from forgiving-list semantics. No production parser code was changed.

## Verification

The source test and Fuzz seed are committed on `main`. Exact-head cross-platform CI and bounded relative-selector Fuzz both passed.

## Follow-up

Continue grouping CSS parser regressions and Fuzz seeds in root `css_test.go`. Change parser implementation only when a failing case demonstrates a standards-relevant defect.
