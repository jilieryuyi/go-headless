# Stage 142 — CSS `:has()` escaped quotes and attribute delimiter contents

## Goal

Verify that escaped quote characters do not terminate quoted CSS attribute values and that commas, brackets, and parentheses inside those values remain string content within nested functional selectors.

## Plan

- [x] Cover escaped quotes in double- and single-quoted attribute values.
- [x] Include commas, brackets, and parentheses inside quoted values.
- [x] Combine the attribute selectors with nested `:is()` and `:where()`.
- [x] Assert serialize/parse round-trip and rejection of malformed quoted values.
- [ ] Verify exact-head regular CI across Ubuntu, macOS, and Windows (run [50243676451](https://github.com/jilieryuyi/go-headless/actions/runs/50243676451); macOS queued at latest check).
- [x] Verify exact-head bounded relative-selector Fuzz workflow (run [50243676383](https://github.com/jilieryuyi/go-headless/actions/runs/50243676383)).

## Implementation

Added `TestCSSHasEscapedQuotesAndAttributeDelimiterContents` to root `css_test.go` and added a corresponding seed to the relative-selector Fuzz corpus. The regression covers escaped double and single quotes, commas, a closing square bracket, parentheses, and a hexadecimal CSS string escape inside nested functional selectors.

No production parser code was changed.

## Verification

The source test is committed on `main`. Bounded relative-selector Fuzz passed; Ubuntu and Windows CI passed, while macOS was still queued at the latest check.

## Follow-up

Continue grouping CSS parser regressions and Fuzz seeds in root `css_test.go`. Expand parser implementation only if a reproducible standards-relevant defect is demonstrated.
