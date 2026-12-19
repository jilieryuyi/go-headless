# Stage 462 — Deep CSS custom-property dependency chains

## Goal

Protect custom-property dependency graph traversal against deep acyclic chains and verify that a long chain resolves to its terminal value without being misclassified as a cycle.

## Planned changes

- Audit the explicit-stack DFS in `findCSSCustomPropertyCycles` and recursive value substitution in `resolveCSSVariablesWithCycle`.
- Add a generated stylesheet with a long acyclic chain of custom properties ending in a concrete value.
- Assert the first and intermediate properties resolve correctly and the ordinary-property consumer receives the terminal value.
- Add a long chain with a terminal missing reference and fallback to verify invalid propagation and recovery do not become false cycles.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 463.

## Progress

- [ ] Audit deep-chain traversal and recursive substitution behavior.
- [ ] Add long acyclic and fallback-terminated dependency-chain tests in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
