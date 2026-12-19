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

- [x] Audit `findCSSCustomPropertyCycles`: completed nodes remain state=2, while each active DFS path is tracked separately; back-edges mark only the active path segment belonging to that cycle.
- [x] Add `TestCSSMultipleCustomPropertyCycleComponentsAreIsolated` in root `css_test.go`, covering two disjoint two-node cycles, a one-way edge between them, downstream fallback consumers, and a disconnected inherited reference.
- [x] No implementation change indicated by source audit; DFS state/path handling is designed to distinguish completed components and active cycles.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `93e20c0b175c14ea1394bae19f329f4fb9edc9cc` checked; workflow runs: Go queued [50428235162](https://github.com/jilieryuyi/go-headless/actions/runs/50428235162); CSS has relative-selector fuzz queued [50428235187](https://github.com/jilieryuyi/go-headless/actions/runs/50428235187).

## Status

IMPLEMENTED; VALIDATION PENDING.
