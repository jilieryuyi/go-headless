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

- [x] Audit `computeNodeStyleCached`: it computes/caches the parent first, copies inherited properties into the child, snapshots inherited custom properties before local candidates, restores cycle-invalid local properties from that snapshot, and caches the child's final computed values.
- [x] Add `TestCSSCycleRecoveredCustomPropertiesPropagateToDescendants` in root `css_test.go`, covering two independent cycle pairs at the middle level, grandchild inheritance and shorthand consumption, and a sibling descendant's local override.
- [x] No implementation change indicated by the source audit; the snapshot/restore order preserves the correct parent computed values.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `69d2ac3bb01b251edd9df893fe05e817c1b33e08` checked; workflow runs: CSS has relative-selector fuzz queued [50428634988](https://github.com/jilieryuyi/go-headless/actions/runs/50428634988); Go queued [50428635008](https://github.com/jilieryuyi/go-headless/actions/runs/50428635008).

## Status

IMPLEMENTED; VALIDATION PENDING.
