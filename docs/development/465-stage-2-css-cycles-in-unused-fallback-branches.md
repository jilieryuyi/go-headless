# Stage 465 — CSS dependency cycles hidden in unused fallbacks

## Goal

Verify that custom-property cycle detection includes references nested in fallback branches even when the primary var() reference would successfully resolve at runtime. The dependency graph must follow CSS custom-property dependency semantics, not only the branch selected during substitution.

## Planned changes

- Audit `cssCustomPropertyReferences` traversal of nested fallback function bodies and compare it with runtime fallback short-circuiting.
- Add a case where `--a` has a valid primary reference but its unused nested fallback references `--b`, while `--b` references `--a`; both must be cycle-invalid and recover inherited computed values.
- Add a control proving a nested fallback reference that does not close a cycle does not invalidate the property.
- Add a deeper nested fallback path to ensure dependency extraction does not stop at the first nested function.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 466.

## Progress

- [ ] Audit recursive dependency extraction in nested fallback branches.
- [ ] Add unused-fallback cycle, non-cyclic fallback, and deeper nested-fallback regression tests in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
