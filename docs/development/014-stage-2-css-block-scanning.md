# Stage 2 CSS block scanning and recovery

## Scope

Replace first-opening/first-closing-brace parsing with a bounded scanner that tracks nested braces, quoted strings, and escapes. This prevents nested at-rule bodies from leaking into the top-level rule stream.

## Behavior

- Locate rule-opening braces without treating braces inside quoted strings as syntax.
- Match nested blocks by brace depth while respecting quoted strings and escaped characters.
- Skip at-rule blocks as a whole, including nested blocks, rather than accidentally applying their inner declarations outside the at-rule.
- Strip CSS comments without removing comment-like text inside quoted strings.
- Continue after invalid selectors or declarations when the surrounding block is balanced.
- Stop on unterminated blocks because a safe top-level recovery boundary cannot be determined.

## Tests

Tests are colocated in `css_test.go`. They cover nested at-rules, strings containing braces/comment markers, recovery after invalid rules, and unterminated input.

## Limitations

This is not a full CSS Syntax tokenizer. Escapes, media-query evaluation, and standards-complete error recovery remain future work.


## Follow-up: declaration token validation and fuzzing

- Reject malformed property-name tokens (whitespace, punctuation, and numeric-leading names) while accepting custom properties (`--*`) and vendor-prefixed properties.
- Add `FuzzParseCSSNoPanic` in the colocated `css_test.go`, seeded with nested at-rules, quoted braces, comments, malformed declarations, and custom properties.
- The fuzz target checks parser panic safety and deterministic output for identical inputs.
- CI for the preceding scanner commit had Ubuntu tests/vet passing while Windows was still running and macOS queued at inspection time. This follow-up has its own CI run; no result is assumed.
