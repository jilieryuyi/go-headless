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
- [ ] Add direct and variable-substituted regression tests.
- [ ] Fix demonstrated token classification gaps while preserving source token semantics where appropriate.
- [ ] Record focused/full tests and vet when execution evidence is available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

PLANNED.
