# Stage 2 CSS declaration validation and fuzzing

## Scope

Harden declaration parsing with property-name token validation and add a fuzz target for CSS rule/declaration parsing.

## Behavior

- Reject empty, numeric-leading, whitespace-containing, and punctuation-containing property names.
- Continue accepting ordinary names, vendor-prefixed names, and custom properties beginning with `--`.
- Keep malformed declarations isolated by semicolon-delimited declaration boundaries.
- Fuzz `parseCSS`, `ParseInlineStyle`, and selector-list parsing for panic safety and deterministic output.

## Tests

Tests and fuzz target are colocated in `css_test.go`. Seed cases cover empty input, nested at-rules, braces/comment markers in strings, malformed declarations, unterminated strings/comments, and custom properties.

## Verification

The new commit requires its own Linux/macOS/Windows CI run. Fuzz execution beyond seed corpus is an additional local/CI activity and is not claimed unless explicitly run.

## Limitations

This remains a bounded parser, not a complete CSS Syntax tokenizer or standards-complete recovery implementation.
