# Stage 166 — CSS ASCII whitespace trimming

## Goal

Use CSS's five whitespace code points (space, tab, LF, CR, FF) for trimming CSS syntax. Go's `strings.TrimSpace` also trims Unicode whitespace such as NBSP, which can silently change property names, values, selector arguments, and `!important` recognition.

## Plan

1. Add regressions proving ASCII CSS whitespace is trimmed but NBSP remains part of CSS tokens.
2. Cover declaration property/value boundaries and the trailing `!important` annotation.
3. Add a small `trimCSSWhitespace` helper and replace CSS syntax trimming sites that currently use `strings.TrimSpace`.
4. Preserve NBSP in authored values; reject it where it makes a property identifier or keyword invalid.
5. Keep tests in root `css_test.go`; validate exact production head and record CI independently.

## Progress

- [x] Audited every `strings.TrimSpace` use in `css.go`; all occur in CSS syntax or CSS value handling.
- [ ] Add regressions for NBSP around property names, values, and `!important`.
- [ ] Replace Unicode-wide trimming with CSS-whitespace-only trimming.
- [ ] Run full tests/vet and bounded CSS Fuzz; CI does not block subsequent stages.
