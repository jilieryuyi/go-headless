# Stage 463 — Escaped identifiers in CSS custom-property dependency cycles

## Goal

Ensure CSS escape decoding is applied consistently while extracting dependency edges for cycle detection, including escaped `var` function names and escaped custom-property identifiers.

## Planned changes

- Audit `findCSSVarFunctionOpen`, `decodeCSSCustomPropertyName`, and `cssCustomPropertyReferences` as used by dependency graph construction.
- Add a child-local cycle where one reference uses an escaped custom-property identifier; cycle members must be invalidated and restore inherited computed values.
- Add a cycle where the `var` function name itself is escaped; it must participate in cycle detection rather than bypass it.
- Add a non-cyclic escaped reference control to verify normal substitution still resolves.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 464.

## Progress

- [ ] Audit escape decoding across dependency extraction and cycle detection.
- [ ] Add escaped-name, escaped-function, and non-cyclic escaped-reference tests in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
