# Stage 433 — CSS variable-backed border shorthand cascade fallback boundaries

## Goal

Verify that ambiguous variable-backed border shorthand expansion does not erase independently declared border width longhands and that valid later declarations still participate in the cascade.

## Planned changes

- Cover an ambiguous substituted border shorthand following an earlier width longhand.
- Cover an ambiguous shorthand followed by a later width longhand.
- Cover important/non-important interactions where the unsupported shorthand must not synthesize width candidates.
- Keep tests in root `css_test.go`; only fix demonstrated cascade defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 434.

## Progress

- [x] Stages 426–432 cover unique/multiple width tokens, named widths, zero, casing, token ordering, and non-width token isolation.
- [ ] Add cascade regressions for ambiguous shorthand fallbacks.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
