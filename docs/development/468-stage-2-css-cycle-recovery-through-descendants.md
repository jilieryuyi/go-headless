# Stage 468 — Propagate cycle-recovered custom properties through descendants

## Goal

Verify that when a middle element's local custom-property declarations form a dependency cycle and are invalidated at computed-value time, the restored inherited computed values become the correct inheritance source for deeper descendants. A descendant's own valid override must remain local and must not mutate ancestor or sibling computed styles.

## Planned changes

- Audit the ordering in `computeNodeStyleCached`: parent computed-style retrieval, inherited custom-property snapshot, cycle invalidation, and cache population.
- Add a three-level tree where the middle element has a two-property cycle and restores both inherited custom-property values.
- Verify a grandchild inherits those restored values and resolves an ordinary property and a shorthand from them.
- Add a second grandchild with a valid local override; verify the override is local and does not affect the first grandchild or middle element.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 469.

## Progress

- [ ] Audit computed-style cache and inherited custom-property snapshot ordering.
- [ ] Add three-level cycle-recovery inheritance and descendant-local-override regression test in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
