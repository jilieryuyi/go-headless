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
- [ ] Add parsing and computed-style regressions for case-distinct custom property names.
- [ ] Fix parsing and lookup normalization without changing ordinary property-name matching.
- [ ] Run tests/vet and bounded CSS Fuzz; record exact-head CI results.
