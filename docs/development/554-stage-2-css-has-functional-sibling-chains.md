# Stage 554 — Functional pseudo-classes in mixed :has() sibling chains

## Goal
Verify nested functional pseudo-classes preserve selector semantics and namespace resolution when used as intermediate and terminal compounds in mixed sibling-relative selector chains.

## Scope
- Cover `:is()` as an intermediate sibling compound with multiple alternatives.
- Cover `:where()` as a namespace-qualified terminal compound.
- Cover `:not()` and nested `:not(:is(...))` as intermediate sibling filters.
- Include positive and negative cases for excluded classes and wrong namespaces.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Reviewed existing functional pseudo-class matching and namespace propagation in relative selector compounds.
- [ ] Add nested `:is()` / `:where()` positive cases in mixed `+` / `~` chains.
- [ ] Add `:not()` / nested functional negative cases and namespace controls.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 555 regardless of CI queue/failure.

## Acceptance
- Functional pseudo-classes preserve intermediate compound and sibling combinator constraints.
- Namespace-qualified terminal compounds resolve correctly inside `:where()` and `:is()`.
- `:not()` rejects excluded intermediate siblings without broadening sibling matching.

## Status
PLANNED.
