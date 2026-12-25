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
- [x] Replaced all 29 `strings.TrimSpace` sites with `trimCSSWhitespace` and added the exact CSS whitespace cutset (production commits `82f762a4`, `55a08f82`).
- [x] Ubuntu and Windows Go tests/vet passed on corrected production head `55a08f82` in run `50257167348`.
- [ ] macOS remains queued in `50257167348`.
- [x] Bounded CSS Fuzz passed on corrected production head in run `50257167452`.
- Note: initial implementation commit `82f762a4` used an incorrectly escaped cutset; CI caught the regression, and `55a08f82` corrected it.
