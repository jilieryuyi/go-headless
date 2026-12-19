# Stage 455 — CSS custom-property name case sensitivity

## Goal

Lock down case-sensitive custom-property lookup during `var()` substitution, including escaped identifiers whose decoded names differ only by case.

## Planned changes

- Audit custom-property declaration storage, inherited map construction, and `resolveCSSCustomPropertyWithCycle` lookup for accidental case folding.
- Add tests proving `--Tone` and `--tone` are distinct declarations and references.
- Add a fallback test proving a case-mismatched reference uses its fallback rather than resolving another property's value.
- Add an escaped-name control proving escape decoding preserves case while normalizing only CSS escapes.
- Keep tests in root `css_test.go`; modify implementation only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 456.

## Progress

- [ ] Audit declaration storage, inheritance, and lookup case handling.
- [ ] Add case-sensitive and escaped-name regression tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
