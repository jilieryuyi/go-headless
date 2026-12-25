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
- [x] Add three direct regressions in root `css_test.go` for `calc()` in margin/border-width and nested `var()` fallback in padding (test commit `3eaa4dbb7bd81287c6916fa2a85c57e22920d277`).
- [x] Replaced `strings.Fields` with `splitCSSWhitespace`, respecting nested parentheses/brackets/braces, strings, and CSS escapes (production commit `b4d6196f3e63b06fc9eb31a513bfb5b09c60e040`).
- [x] Ubuntu and Windows Go tests/vet passed on exact production head in run `50255543260`.
- [ ] macOS Go tests/vet remains queued in run `50255543260`.
- [x] Bounded CSS Fuzz passed on exact production head in run `50255543152`. Continue development independently.
