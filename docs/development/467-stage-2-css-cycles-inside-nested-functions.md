# Stage 467 — Cycles discovered inside nested CSS functions

## Goal

Verify that dependency graph extraction discovers var() references nested inside ordinary CSS functions and that cycles spanning different function wrappers invalidate only the participating custom properties.

## Planned changes

- Audit scanning behavior in `cssCustomPropertyReferences` when a var() call is nested inside functions such as `calc()` and `min()`.
- Add a two-node cycle where each custom-property reference is nested under a different ordinary function; verify inherited computed values are restored.
- Add an acyclic nested-function reference control and an ordinary-property consumer.
- Add a nested fallback within an ordinary function to ensure dependency traversal continues through both nesting layers.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 468.

## Progress

- [ ] Audit nested-function scanning in custom-property dependency extraction.
- [ ] Add nested-function cycle, acyclic control, and nested-fallback regression tests in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
