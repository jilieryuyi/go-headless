# Stage 389 — Tokenize escaped namespace URL function names

## Goal

Recognize the CSS `url()` function by its decoded CSS identifier, not only by a literal case-insensitive `url(` byte prefix.

## Audit findings

- `parseCSSNamespaceAtRule` currently recognizes URL functions using `asciiLower(rest[:4]) == "url("`.
- CSS function names are CSS identifiers and can contain escapes; a URL function whose identifier decodes to `url` should not be rejected solely because the source spelling is escaped.
- The namespace parser already has CSS identifier escape decoding and token boundary helpers that can be reused.
- Keep quoted and unquoted URL payload validation unchanged.
- Tests remain colocated in root `css_test.go`.

## Planned changes

- Scan a complete CSS identifier token at the start of the namespace URI prelude.
- Decode the token and recognize `url` case-insensitively only when immediately followed by an opening parenthesis.
- Reuse existing quoted-string and unquoted URL payload validators.
- Add tests for hexadecimal/simple escaped URL function names, mixed case, and non-function lookalikes.
- Run focused/full Go tests, vet, exact-head CI, and CSS fuzzing; CI failures or queued jobs do not block Stage 390.

## Progress

- [x] Audit literal-only URL function detection and identify escaped function-name incompatibility.
- [ ] Recognize URL functions using decoded CSS identifier tokens.
- [ ] Add colocated escaped-function and lookalike regressions in `css_test.go`.
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

PLANNED; audit complete. Stage 388 validation remains independently tracked.
