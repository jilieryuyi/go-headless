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
- [x] Added `:is()` intermediate alternatives and namespace-qualified `:where()` terminal compounds in mixed sibling chains.
- [x] Added `:not()` and nested `:not(:is(...))` cases with excluded-class and wrong-namespace controls.
- [x] No production-code defect demonstrated; existing functional matching and relative-selector logic are retained.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 555 regardless of CI queue/failure.

## Acceptance
- Functional pseudo-classes preserve intermediate compound and sibling combinator constraints.
- Namespace-qualified terminal compounds resolve correctly inside `:where()` and `:is()`.
- `:not()` rejects excluded intermediate siblings without broadening sibling matching.

## Status
IMPLEMENTED; VALIDATION PENDING.

## CI snapshot

- CSS relative-selector Fuzz run [50447267037](https://github.com/jilieryuyi/go-headless/actions/runs/50447267037), on test commit `57fea13d2206059bc91a38720d3bcc6a35d17b0b`: **in progress**.
- Go run [50447266957](https://github.com/jilieryuyi/go-headless/actions/runs/50447266957), same test commit: **queued**.
- Stage validation remains pending.
