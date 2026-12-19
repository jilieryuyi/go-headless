# Stage 418 — CSS var()-backed shorthand importance propagation

## Goal

Verify that longhands expanded from a variable-backed shorthand retain the originating declaration's `!important` priority and compete correctly against independently authored longhands.

## Planned changes

- Test normal variable-backed shorthand against an important longhand.
- Test important variable-backed shorthand against a later normal longhand.
- Test important variable-backed shorthand against an important longhand using source order.
- Verify every expanded box-model side uses the expected value.
- Keep tests in root `css_test.go`; fix only proven candidate-priority defects.

## Progress

- [x] Stage 416 covered shorthand substitution validity and source order.
- [x] Stage 417 covered CSS-wide keyword strings produced by substitution.
- [ ] Add computed-style importance propagation regressions.
- [ ] Record Go CI and CSS fuzz independently. CI does not block Stage 419.

## Status

PLANNED.
