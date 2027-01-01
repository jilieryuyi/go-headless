# Stage 1467 — nested empty descendants margin propagation

## Scope

Extend the hidden promoted modern inline flow-root regression with a two-level empty descendant chain beneath the existing atomic child.

## Cases added

- Deep empty descendant positive margins (+7px/+11px) propagate through the empty nested wrappers and contribute 11px to the atomic formatting context's content height.
- Deep empty descendant mixed margins (+11px/-7px) propagate as a +4px collapsed strut; surrounding sibling gaps remain independently asserted.

The existing child-level margin cases remain unchanged. The fixture now includes nested empty wrappers with zero margins by default, and explicit deep margins only in the new cases.

## Status

- [x] Add nested empty descendant chain to the existing grouped fixture.
- [x] Add positive and mixed-sign deep descendant margin propagation cases.
- [x] Keep tests grouped in layout_test.go; no production change or new test file.
- [ ] Run focused regression and full local Go test suite; validation pending.
- [x] Ignore CI results as a development gate.
