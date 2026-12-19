# Stage 439 — CSS variable-backed border shorthand escaped width-token identifiers

## Goal

Ensure CSS escapes in border shorthand width components are interpreted as CSS identifier/number tokens after custom-property substitution, without treating escaped whitespace or escaped delimiters as component separators.

## Planned changes

- Add direct border shorthand tests for escaped named width keywords and escaped dimension units.
- Add equivalent custom-property and nested `var()` fallback cases.
- Cover escaped whitespace within an identifier so it cannot become a false width candidate.
- Preserve rejection of multiple width candidates and CSS-wide keyword boundaries.
- Keep tests beside CSS implementation in root `css_test.go`.
- Change `css.go` only where a test demonstrates an actual classification gap.
- Track Go CI and CSS fuzz independently; do not block Stage 440 on CI.

## Progress

- [x] Audit existing identifier escape decoding and border width classification.
- [x] Identify the classification boundary: `isCSSBorderWidthComponent` currently compares named keywords and parses dimensions without first decoding CSS escapes.
- [x] Add `TestCSSVarBorderShorthandRecognizesEscapedWidthTokens` in root `css_test.go` for escaped named widths, escaped dimension units, custom-property substitution, fallback substitution, escaped whitespace, and multiple-width rejection.
- [x] Fix `isCSSBorderWidthComponent` to decode CSS escapes for classification while retaining the original authored token as the expanded width value.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head Go CI [50424609347](https://github.com/jilieryuyi/go-headless/actions/runs/50424609347) and CSS fuzz [50424609402](https://github.com/jilieryuyi/go-headless/actions/runs/50424609402) are queued for test commit `ed56ebf226e6c609b4d6e02f096e430e089075fe`. CI does not block Stage 440.

## Status

IMPLEMENTED; VALIDATION PENDING.
