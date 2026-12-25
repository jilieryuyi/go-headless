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
- [x] Add `TestCSSVarBorderShorthandRejectsMultipleWidthCandidates` in root `css_test.go` (`65fea05`), covering named+length, zero+named, duplicate named, and zero+length ambiguity.
- [x] Confirm the existing `expandCSSDeclaration` returns only the original shorthand when more than one width component is found; no implementation change was required. A single `thick` token still expands to all four width longhands.
- [ ] Go CI for the test commit is pending/awaiting Actions listing. Local Go tests/vet have not been run. CI does not block Stage 432.

## Status

IMPLEMENTED; VALIDATION PENDING.
