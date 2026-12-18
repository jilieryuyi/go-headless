# Stage 161 — CSS shorthand top-level whitespace tokenization

## Goal

Ensure box-model shorthand expansion splits values only on top-level CSS whitespace. Whitespace inside functional tokens such as `calc()` and nested `var()` fallbacks belongs to the token and must not prevent one-to-four-value shorthand expansion.

## Plan

1. Add direct expansion regressions for `margin`, `padding`, and `border-width` values containing nested functions with internal whitespace.
2. Reproduce the current `strings.Fields` split behavior.
3. Replace it with a small scanner that respects CSS escapes, quoted strings, and nested component delimiters.
4. Keep tests in root `css_test.go`; validate exact-head CI independently of ongoing development.

## Progress

- [x] Inspected `expandCSSDeclaration`; it currently uses `strings.Fields`, which splits inside functions such as `calc(100% - 2px)`.
- [ ] Add direct shorthand expansion regressions in root `css_test.go`.
- [ ] Implement top-level CSS whitespace tokenization and verify all existing shorthand/cascade tests.
- [ ] Run tests/vet and bounded CSS Fuzz; record platform results without making CI a development gate.
