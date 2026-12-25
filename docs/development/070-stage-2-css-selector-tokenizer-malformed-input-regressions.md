# Stage 070 — CSS selector tokenizer malformed-input regression coverage

## Goal

Strengthen regression coverage around the CSS selector tokenizer's structural boundaries so malformed input is rejected deterministically and escaped or nested syntax remains intact.

## Implementation

This stage adds focused tests around the existing `tokenizeCSSSelector` implementation and selector-list recovery. It does not change the supported selector grammar.

## Regression coverage

- Reject unmatched closing square brackets and parentheses.
- Reject unterminated quoted attribute values and functional pseudo-classes.
- Reject a dangling terminal escape.
- Preserve combinators and commas inside quoted attribute values.
- Preserve escaped combinators and hexadecimal escapes, including their optional whitespace terminator.
- Preserve nested functional pseudo-class contents and quoted nested delimiters.
- Ensure malformed selector-list branches do not prevent a valid neighboring branch from being recovered.
- Keep all CSS tests together in `css_test.go`.

## Verification

GitHub Actions Run 497 completed successfully on Ubuntu, macOS, and Windows. Both `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on all three platforms. Stage 070 is accepted.
