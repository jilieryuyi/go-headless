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

- [x] Audit found `splitCSSWhitespace` stayed in quote state after LF/CR/form-feed, so later top-level shorthand components remained incorrectly grouped.
- [x] Add `TestCSSSplitWhitespaceResumesAfterBadStringNewlines` in root `css_test.go`, covering all three newline forms, nested `calc()` grouping, and shorthand expansion.
- [x] Fix `css.go`: end the bad-string quote state and reprocess the newline through normal top-level whitespace handling.
- [x] Preserve escaped-newline handling and ordinary quoted-string grouping in explicit regression cases.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Focused/full tests and vet remain unverified outside CI.
- [x] Exact test-head `340f5121c455d3ee03255deb7dad28e5a32fd5a7`: CSS fuzz [50430991536](https://github.com/jilieryuyi/go-headless/actions/runs/50430991536) passed.
- [ ] Go [50430991495](https://github.com/jilieryuyi/go-headless/actions/runs/50430991495) remains queued.

## Status

IMPLEMENTED; VALIDATION PENDING.
