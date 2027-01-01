# Stage 169 — Escaped identifier boundaries before var()

## Goal

Do not interpret a `var(` substring as a CSS function when it is immediately preceded by a CSS-escaped character that belongs to the same identifier. A simple escape can decode to punctuation, so checking only the previous raw byte for ASCII/non-ASCII name characters is insufficient.

## Plan

1. Add regressions for a simple escaped punctuation prefix (for example, `\\?var(--theme)`) in substitution and dependency scanning.
2. Add controls for whitespace-separated real functions and even-backslash sequences where the punctuation is not escaped.
3. Introduce a source-aware preceding-name-byte helper that recognizes an immediately escaped preceding byte, accounting for consecutive backslashes.
4. Use the helper consistently in variable substitution and dependency scanning.
5. Keep tests in root `css_test.go`; validate exact production head with tests/vet and bounded CSS Fuzz. CI remains non-blocking.

## Progress

- [x] Audit found the Stage 167 byte predicate handles ordinary and UTF-8 name bytes but cannot tell whether preceding punctuation was escaped.
- [x] Added regressions for escaped punctuation, whitespace separation, and even/odd backslash parity in root `css_test.go` (test commit `3d34c6ac`).
- [x] Added `isCSSNameByteBefore` and applied it to both variable substitution and dependency scanning (production commit `70573504`).
- [x] Ubuntu and Windows Go tests/vet passed on exact production head `70573504` in run `50258423353`.
- [ ] macOS remains queued in `50258423353`.
- [x] Bounded CSS Fuzz passed on exact production head in run `50258424196`.
- [x] Pre-fix test commit `3d34c6ac` failed on the escaped-punctuation cases as intended; the source-aware fix resolves those regressions.
