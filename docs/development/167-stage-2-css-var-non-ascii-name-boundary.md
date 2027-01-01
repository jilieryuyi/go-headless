# Stage 167 — CSS non-ASCII identifier boundaries in var() scanning

## Goal

Do not recognize an ASCII `var(` substring as a CSS function when it is attached to a preceding non-ASCII identifier character. CSS name code points include non-ASCII characters; the byte-level name-boundary helper must account for UTF-8 bytes.

## Plan

1. Add regressions for `évar(--theme)` in both variable substitution and custom-property dependency scanning.
2. Confirm the current byte-level `isCSSNameByte` omits bytes at or above 0x80.
3. Treat non-ASCII UTF-8 bytes as name bytes at this boundary; preserve existing ASCII, escape, and punctuation behavior.
4. Keep tests in root `css_test.go`; validate exact production head with tests/vet and bounded CSS Fuzz.

## Progress

- [x] Audit found `isCSSNameByte` only recognizes ASCII name bytes and escapes, even though CSS identifiers permit non-ASCII name code points.
- [x] Added regressions for `évar(--theme)` adjacency in substitution and dependency scanning, plus a separated-function control case (test commit `7d03ba24`).
- [x] Updated `isCSSNameByte` to treat UTF-8 bytes as CSS name bytes at the `var()` boundary (production commit `7016fd8b`).
- [x] Ubuntu and Windows Go tests/vet passed on exact production head `7016fd8b` in run `50257484635`.
- [ ] macOS remains queued in `50257484635`.
- [x] Bounded CSS Fuzz passed on production head in run `50257484742`. CI does not block later work.
