# Stage 440 — CSS variable-backed border shorthand escaped CSS-wide keyword boundaries

## Goal

Ensure escaped CSS-wide keywords remain indivisible CSS-wide components after custom-property substitution and cannot be mistaken for an ordinary border shorthand component while a width token is expanded.

## Planned changes

- Cover escaped spellings of `inherit`, `initial`, `unset`, `revert`, and `revert-layer`.
- Test direct values, custom-property values, and nested fallback substitution.
- Confirm mixed CSS-wide keyword plus width candidates do not expand border width longhands.
- Keep tests in root `css_test.go`; modify `css.go` only for a demonstrated classifier gap.
- Track Go CI and CSS fuzz independently; CI does not block Stage 441.

## Progress

- [x] Audit shows `isCSSWideKeywordComponent` compares raw source spelling, unlike the Stage 439 escaped-width classifier.
- [ ] Add direct, variable, and fallback regression matrix.
- [ ] Decode CSS escapes before CSS-wide keyword classification while retaining existing case-insensitive behavior.
- [ ] Record focused/full tests and vet when execution evidence is available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

PLANNED.
