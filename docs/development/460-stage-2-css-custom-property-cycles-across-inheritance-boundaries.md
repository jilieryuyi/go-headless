# Stage 460 — CSS custom-property dependency graphs across inheritance boundaries

## Goal

Verify that custom-property dependency cycles are computed per element, after inherited custom properties have already been computed on the parent. A child's declarations must not retroactively turn the parent's raw declaration graph into a cycle.

## Planned changes

- Audit parent style computation, inherited custom-property copying, local cascade application, and per-element cycle detection in `computeNodeStyleCached`.
- Add a parent/child case where the parent computes `--tone: var(--accent, orange)` with `--accent: teal`, and the child locally defines `--accent: var(--tone)`. The child must resolve from the parent's computed `--tone`, not form a cross-element cycle.
- Add a sibling case proving a cycle introduced by one child does not affect another sibling's inherited values.
- Add a child-local cycle case proving a cycle entirely within the child's computed custom-property set invalidates its members and restores the parent's inherited computed values.
- Verify ordinary-property consumers see the computed values.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 461.

## Progress

- [x] Audit `computeNodeStyleCached`: parent styles are computed first, inherited custom properties are copied as computed values, and cycle detection runs on the child's resulting custom-property set.
- [x] Add `TestCSSCustomPropertyCyclesAreScopedToInheritanceBoundary` in root `css_test.go`, covering parent-computed references used by child declarations, sibling isolation, child-local cycles, inherited recovery, and ordinary-property consumers.
- [x] No implementation change indicated by the audit; per-element dependency graph construction matches the intended inheritance boundary.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `cbdf9caa141a8f46325a4be0872d2ecacaa5814c` checked; no push workflow runs returned at initial lookup.

## Status

IMPLEMENTED; VALIDATION PENDING.
