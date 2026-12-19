# Stage 431 — CSS variable-backed border shorthand multiple-token ambiguity

## Goal

Verify that border shorthand expansion remains conservative when substituted values contain multiple width candidates, duplicate named width tokens, or mixed zero/length tokens.

## Planned changes

- Cover duplicate named widths and named-width plus pixel-width combinations.
- Cover zero plus a second width token.
- Confirm ambiguous values do not synthesize any border-width longhands.
- Keep tests in root `css_test.go`; change implementation only for demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 432.

## Progress

- [x] Stages 426–430 cover unique width extraction, named widths, zero, case handling, and style/color order.
- [ ] Add multiple-candidate ambiguity regressions.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
