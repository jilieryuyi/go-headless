# Stage 1465 — cover negative and mixed margins in hidden inline flow-root empty child

## Scope

Extend the existing grouped regression for hidden promoted modern inline flow-root. Keep both display keyword orders, nested display:contents promotion, and external sibling gap checks.

## Cases added

- Empty child with -7px top and -11px bottom margins: adjoining negative margins collapse to -11px; the atomic formatting context's used content height is clamped at 0px.
- Empty child with +11px top and -7px bottom margins: adjoining margins collapse to +4px; the atomic formatting context's content height is 4px.

These complement the existing +7px/+11px positive-margin case and verify that the internal empty-child margin strut preserves positive and negative extrema.

## Status

- [x] Add negative-only and mixed-sign empty-child margin cases to the existing table-driven test.
- [x] Preserve separate atomic-height, child-height, and external leading/trailing gap assertions.
- [x] Keep tests in layout_test.go; no new test file.
- [ ] Run focused regression and full local Go test suite; validation pending.
- [x] Ignore CI results as a development gate.

No production code change in this stage.
