# Stage 164 — CSS grammar ASCII case normalization

## Goal

Apply CSS's ASCII case-insensitive matching consistently across remaining grammar keywords and function names. Avoid Unicode-wide case folding/lowercasing for CSS tokens while preserving case-sensitive custom property identifiers and case-sensitive attribute values.

## Audit scope

- CSS-wide keywords: `inherit`, `initial`, `unset`, `revert`, `revert-layer`.
- Supported overflow keywords.
- Pseudo-class names and `:nth-*` formula keywords.
- Attribute selector `i`/`s` flags and the `of` delimiter.
- `var()` function recognition.

## Plan

1. Add focused regressions for ASCII uppercase/mixed-case acceptance and non-ASCII lookalike rejection.
2. Replace remaining CSS grammar uses of `strings.EqualFold` and `strings.ToLower` with ASCII-only normalization where the token grammar requires it.
3. Do not normalize custom property names, attribute values, or arbitrary authored value text.
4. Keep all tests in root `css_test.go`; run full tests/vet and bounded Fuzz and record exact-head CI.

## Progress

- [x] Audited remaining case-insensitive comparisons and lowercasing in `css.go`.
- [x] Add tests covering CSS-wide keywords, overflow values, pseudo-class names, nth formulas, attribute flags, and `var()` in root `css_test.go` (test commit `6acb753f`).
- [x] The regression exposed that Unicode `strings.ToLower("İ")` normalized a non-ASCII attribute flag to `i`; the pre-fix Ubuntu/Windows test run `50256500673` failed at this assertion as expected.
- [x] Replaced all remaining `strings.EqualFold` and `strings.ToLower` uses in `css.go` with ASCII-only folding for CSS grammar tokens (production commit `109ebb1d`); custom property names and attribute values remain case-sensitive.
- [x] The first production validation exposed a compile-time negation error in the `nth-child(... of ...)` delimiter comparison (runs `50256520408`, `50256520458`); corrected it to an explicit `!=` comparison in commit `7bb0191f`.
- [x] Corrected production head `7bb0191f`: Ubuntu and Windows Go tests/vet passed in run `50256716589`.
- [ ] macOS remains queued in `50256716589`.
- [x] Bounded CSS Fuzz passed on corrected production head in run `50256716613`.
