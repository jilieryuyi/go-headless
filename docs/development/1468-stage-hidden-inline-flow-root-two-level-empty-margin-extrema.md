# Stage 1468 — two-level nested empty margin extrema

## Scope

Extend Stage 1467's empty descendant chain by another nested block level and verify that the complete empty-chain margin strut retains the greatest positive and most negative margins across levels.

## Cases added

- Positive margins distributed across two nested levels (+7/+11 and +13/+5): expected collapsed positive edge is 13px.
- Negative margins distributed across two nested levels (-7/-11 and -5/-13): expected used atomic content height remains 0px.

The existing single-level positive and mixed-sign propagation cases remain. Both `inline flow-root` keyword orders and external sibling-gap assertions remain covered.

## Status

- [x] Add a second nested empty block level to the existing fixture.
- [x] Cover positive margin extrema across levels and negative-only margins across levels.
- [x] Keep tests grouped in layout_test.go; no production change or new test file.
- [ ] Run focused regression and full local Go test suite; validation pending.
- [x] Ignore CI results as a development gate.
