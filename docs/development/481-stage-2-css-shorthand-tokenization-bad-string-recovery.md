# Stage 481 — Resume shorthand component tokenization after CSS bad strings

## Goal
Make the shared CSS component-value whitespace tokenizer recover from bad-string termination consistently with the var() scanners. An unescaped LF, CR, or form-feed ends a CSS string token; the newline then acts as component whitespace, allowing subsequent tokens to be separated for shorthand validation and expansion.

## Planned changes

- Add focused tests for `splitCSSWhitespace` with LF, CR, and form-feed inside quoted bad strings.
- Cover a nested function/fallback token after the bad string to ensure delimiters remain grouped while later top-level components separate.
- Update quote-state handling so an unescaped bad-string newline ends the string and is reprocessed as whitespace.
- Preserve escaped-newline handling and ordinary quoted strings.
- Keep implementation in root `css.go` and tests in root `css_test.go`.
- Record exact-head Go and CSS fuzz CI status; CI does not block Stage 482.

## Progress

- [ ] Audit current whitespace tokenization behavior around bad-string newlines.
- [ ] Add LF/CR/form-feed regression coverage, including nested component values.
- [ ] Fix tokenizer behavior only where the regression demonstrates a mismatch.
- [ ] Run focused/full tests and vet where available; record limitations separately from CI.
- [ ] Record exact-head Go and CSS fuzz CI results.

## Status

PLANNED.
