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
- [ ] Add regression tests for non-ASCII identifier adjacency to `var()`.
- [ ] Fix the name-boundary predicate and validate.
- [ ] Record exact-head CI; queue/failure does not block later work.
