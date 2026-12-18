# Stage 141 — CSS `:has()` escaped parentheses in nested selectors

## Goal

Check that CSS hexadecimal escapes representing parentheses inside identifiers do not affect delimiter tracking, while literal parentheses inside quoted attribute values remain ordinary string content.

## Plan

- [x] Add a two-branch relative selector with escaped closing and opening parentheses in identifiers.
- [x] Combine those identifiers with quoted attribute values containing literal parentheses.
- [x] Assert top-level branch splitting and preservation of decoded escaped identifier characters.
- [x] Assert truncated functional selector input is rejected.
- [x] Verify corrected exact-head regular CI across Ubuntu, macOS, and Windows (run [50243504675](https://github.com/jilieryuyi/go-headless/actions/runs/50243504675)).
- [ ] Verify corrected exact-head bounded relative-selector Fuzz workflow (run [50243504652](https://github.com/jilieryuyi/go-headless/actions/runs/50243504652); still running at the latest check).

## Implementation

Added `TestCSSHasEscapedParenthesesAndQuotedDelimiters` to root `css_test.go` and added the case to the relative-selector Fuzz seed corpus. The test covers hexadecimal CSS escapes for `)` and `(`, quoted attribute strings containing those literal characters, top-level branch splitting, and the decoded identifier text retained by normalization.

An initial assertion expected the internal canonical serializer output to round-trip as source CSS. CI showed that this serializer emits decoded identifier delimiters in its internal representation, so this stage now tests the parser's normalization result directly rather than imposing an unsupported source-text round-trip expectation. A subsequent CI run also identified that one purported malformed fixture still contained its closing function parenthesis; the fixture was corrected to omit that closer. No production parser behavior was changed.

No production parser code was changed.

## Verification

The corrected source test is committed on `main`. Cross-platform CI passed; bounded Fuzz remains in progress.

## Follow-up

Continue grouping CSS parser tests and fuzz seeds in root `css_test.go`. Use standards-shaped escape sequences and quoted component values to probe delimiter handling without changing production behavior absent a demonstrated defect.
