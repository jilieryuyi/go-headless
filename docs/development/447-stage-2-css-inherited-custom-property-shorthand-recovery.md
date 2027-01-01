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
- [x] Add `TestCSSVarBackedShorthandRestoresInheritedCustomPropertyAfterLocalInvalidation` in root `css_test.go`.
- [x] Cover parent-side nested fallback and multi-hop custom-property values; child-side missing-reference and dependency-cycle invalidation; shorthand expansion plus longhand override.
- [x] Audit confirms the current implementation restores inherited computed custom-property values after invalid local declarations and resolves dependent shorthands from the restored map; no implementation change was justified by this regression set.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head CI: [Go 50426143258](https://github.com/jilieryuyi/go-headless/actions/runs/50426143258) queued; [CSS has relative-selector fuzz 50426143387](https://github.com/jilieryuyi/go-headless/actions/runs/50426143387) queued. CI does not block Stage 448.

## Status

IMPLEMENTED; VALIDATION PENDING.
