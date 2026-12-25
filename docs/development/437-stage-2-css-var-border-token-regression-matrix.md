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
- [ ] Focused/full tests and vet: not independently run in this environment; no local execution claim.
- [ ] Exact-head Go CI run [50424126906](https://github.com/jilieryuyi/go-headless/actions/runs/50424126906) and CSS fuzz run [50424127001](https://github.com/jilieryuyi/go-headless/actions/runs/50424127001) are queued for test commit `2a157e1550cc22a2977fa9a80f1a9048948a4792`.

## Status

IMPLEMENTED; VALIDATION PENDING.
