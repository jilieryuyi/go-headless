# Stage 464 — Multiple CSS custom-property cycle components

## Goal

Verify cycle detection when one element contains multiple independent dependency cycles, including a one-way dependency between cyclic components. Every cycle member must be invalidated without contaminating unrelated properties or downstream consumers that can recover with fallback.

## Planned changes

- Audit the explicit DFS state/path bookkeeping in `findCSSCustomPropertyCycles` across multiple roots and completed components.
- Add two disjoint two-node cycles on one element and verify all four members restore their inherited computed values.
- Add a one-way dependency from one cycle component to another and verify both components are still recognized independently.
- Add downstream consumers with valid and missing fallbacks, plus a disconnected acyclic property.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 465.

## Progress

- [ ] Audit DFS traversal state across multiple cyclic components.
- [ ] Add multi-component, one-way-link, fallback-consumer, and disconnected-property regression tests in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
