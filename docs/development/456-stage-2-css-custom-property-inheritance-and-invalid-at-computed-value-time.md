# Stage 456 — CSS custom-property inheritance after computed-value invalidation

## Goal

Verify that custom properties inherit their parent's computed value when a local declaration becomes invalid at computed-value time, and that explicit CSS-wide keywords retain their distinct inheritance/reset behavior.

## Planned changes

- Audit the order in `computeNodeStyleCached`: inherited custom-property snapshot, local custom declaration cascade, variable substitution, and restoration on invalid computed values.
- Add a parent/child/grandchild regression where a child custom-property declaration references a missing variable without fallback; the child must inherit the parent's computed custom-property value and descendants must consume it.
- Add a sibling control where a local custom-property declaration has a valid fallback and therefore overrides the inherited value.
- Cover explicit `inherit`, `unset`, and `initial` on custom properties to distinguish inherited values from the guaranteed-invalid initial value.
- Cover a parent custom property whose own value is invalid, ensuring descendants do not accidentally inherit its raw unresolved declaration.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 457.

## Progress

- [ ] Audit computed-value invalidation and inherited custom-property snapshot/restore.
- [ ] Add inheritance, valid-fallback, CSS-wide keyword, and invalid-parent regression tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
