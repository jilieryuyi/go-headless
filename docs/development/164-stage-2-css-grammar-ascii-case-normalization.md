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
- [ ] Add tests covering CSS-wide keywords, pseudo-class/function names, nth formulas, attribute flags, and `var()`.
- [ ] Apply ASCII-only normalization to CSS grammar tokens and preserve value/name case semantics.
- [ ] Validate exact production head; CI queue/failure does not block subsequent increments.
