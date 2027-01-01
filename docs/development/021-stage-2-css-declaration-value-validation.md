# Stage 2 — CSS declaration value structure validation

## Scope

Reject declaration values with malformed structural token boundaries without attempting property-specific grammar validation or CSS value computation.

## Implementation

- Validate quoted strings, escapes, and balanced component delimiters before accepting a declaration.
- Require correctly nested parentheses, square brackets, and curly braces; reject mismatched or stray closers.
- Reject unterminated strings, trailing escapes, and unescaped newlines in strings. Escaped CRLF continuations inside strings remain accepted.
- Keep recovery bounded: malformed declarations are discarded while declarations after a recoverable semicolon remain parseable.
- Preserve valid function values, data URLs, bracketed components, and brace blocks.

## Tests and organization

- Added malformed-value and valid-structure regression cases to `css_test.go`.
- CSS tests remain consolidated in that single module test file.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/021-stage-2-css-declaration-value-validation.md`

## Verification

- Changes are committed directly to `main`.
- GitHub Actions exact-commit test and vet results are checked after the code commit. No local test execution is claimed through the GitHub connector.

## Limitations

This is structural validation only. It does not implement the full CSS Syntax tokenizer, property-specific value grammars, token serialization, or computed-value resolution.
