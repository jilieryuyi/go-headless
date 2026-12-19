# Stage 461 — CSS cycle membership and dependent fallbacks

## Goal

Verify that cycle detection invalidates only custom properties that participate in a dependency cycle. Properties that merely depend on a cyclic property are not themselves cycle members and may recover through their own fallback.

## Planned changes

- Audit cycle-member extraction in `findCSSCustomPropertyCycles` and subsequent resolution of non-cycle dependents.
- Add a three-node graph where `--a` and `--b` form a cycle while `--dependent` references `--a` with a valid fallback.
- Verify the two cycle members restore inherited computed values, while the dependent property resolves through its fallback.
- Add a control where the dependent has no fallback and therefore becomes invalid and restores its inherited value.
- Add a disconnected acyclic custom property to ensure unrelated graph components remain unaffected.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 462.

## Progress

- [ ] Audit cycle-member classification and resolution of downstream dependents.
- [ ] Add cycle-member, fallback-dependent, no-fallback-dependent, and disconnected-component tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
