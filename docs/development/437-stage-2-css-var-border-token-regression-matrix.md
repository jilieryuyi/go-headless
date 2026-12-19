# Stage 437 — CSS variable-backed border shorthand keyword boundary regression matrix

## Goal

Consolidate edge-case coverage for border shorthand token classification so width extraction remains stable across whitespace, ordering, and variable fallback combinations.

## Planned changes

- Add a compact table-driven regression matrix for valid whitespace-separated width tokens and invalid fallback candidates.
- Include supported pixel widths and ensure tabs/newlines do not alter token boundaries.
- Confirm nested variable fallback substitution preserves the same unique-width rule.
- Keep tests in root `css_test.go`; avoid duplicating existing focused regression coverage where practical.
- Track Go CI and CSS fuzz independently. CI does not block Stage 438.

## Progress

- [x] Stages 426–436 cover border width tokens, ambiguity, fallback, cascade, and CSS-wide keywords.
- [x] Add `TestCSSVarBorderShorthandWhitespaceAndFallbackRegressionMatrix` in root `css_test.go` for tab/newline token boundaries, nested fallback width extraction, multiple-width rejection, and CSS-wide keyword rejection.
- [x] Source audit confirms `splitCSSWhitespace` and `isCSSBorderWidthComponent` preserve the intended supported-subset behavior; no implementation change was warranted by this regression matrix.
- [ ] Record focused/full tests and vet when execution evidence is available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

IMPLEMENTED; VALIDATION PENDING.
