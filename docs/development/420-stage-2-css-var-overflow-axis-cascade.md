# Stage 420 — CSS var()-backed overflow shorthand axis cascade

## Goal

Verify that variable-backed `overflow` shorthand expansion produces both axis candidates with the originating declaration's cascade metadata, and that axis-specific declarations win or lose according to importance and source order.

## Planned changes

- Test a two-value variable-backed overflow shorthand against later normal axis declarations.
- Test important shorthand against normal axis declarations.
- Test important axis declarations against important shorthand expansion.
- Verify both axes independently.
- Keep tests in root `css_test.go`; fix only a demonstrated defect.

## Progress

- [x] Stage 419 added coverage for inherited and multi-hop custom-property chains feeding box-model shorthands.
- [ ] Add axis-cascade regression tests for variable-backed overflow.
- [ ] Record Go CI and CSS fuzz independently. CI does not block Stage 421.

## Status

PLANNED.
