# Stage 447 — CSS custom-property inherited fallback and shorthand recovery

## Goal

Lock down computed-value behavior when local custom-property declarations become invalid and inherited custom-property values must be restored before shorthand substitution.

## Planned changes

- Test inherited multi-hop custom-property values consumed by shorthands.
- Test invalid local custom-property values (missing references and cycles) falling back to inherited computed values.
- Test nested fallback chains where a child shorthand consumes an inherited custom property whose parent-side value used fallback substitution.
- Verify later longhands still compete with expanded shorthand declarations using importance and source-order metadata.
- Keep tests in root `css_test.go`; change implementation only for a demonstrated regression.
- CI does not block Stage 448.

## Progress

- [x] Audit existing custom-property resolution, cycle detection, inheritance snapshot, and shorthand expansion paths.
- [ ] Add focused inherited-invalid-custom-property regression tests.
- [ ] Fix any demonstrated defect.
- [ ] Record local test/vet evidence when available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

PLANNED.
