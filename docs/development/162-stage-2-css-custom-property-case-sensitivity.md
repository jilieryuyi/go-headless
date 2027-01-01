# Stage 162 — CSS custom-property case sensitivity

## Goal

Preserve the case-sensitive identity of CSS custom properties from declaration parsing through computed-style lookup. Ordinary CSS property names are ASCII case-insensitive; custom property names beginning with `--` are case-sensitive and must not be Unicode-lowercased.

## Plan

1. Add regressions for custom properties whose names differ only by ASCII case and by Unicode case-fold lookalikes.
2. Cover both inline declaration parsing and `ComputedStyle.Get` lookup.
3. Preserve custom property names verbatim; normalize ordinary property names with ASCII-only case folding.
4. Keep tests in root `css_test.go`; validate the exact code head and record CI without blocking later work.

## Progress

- [x] Audit found unconditional `strings.ToLower` in declaration parsing and computed-style lookup, including custom properties.
- [x] Add inline parsing and computed-style lookup regressions for ASCII-case and Kelvin-sign/ASCII-k case distinctions in root `css_test.go` (test commit `ce28f2440e4e6e9d27e194941479115bb0a00b5b`).
- [x] Preserve custom property names verbatim in declaration parsing and lookup; normalize ordinary property names with ASCII-only folding (production commit `a8f39e26f30aa1aa209fac49634eb6a65e19c2d7`).
- [x] Ubuntu and Windows Go tests/vet passed on exact production head in run `50255740039`.
- [ ] macOS Go tests/vet remains queued in run `50255740039`.
- [x] Bounded CSS Fuzz passed on exact production head in run `50255740075`. CI does not block the next increment.
