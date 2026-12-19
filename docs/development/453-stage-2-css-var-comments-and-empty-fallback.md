# Stage 453 — CSS var() comments and empty fallback token handling

## Goal

Cover comment-token handling at the boundaries of `var()` function identifiers, custom-property names, and fallback arguments, including the valid empty-fallback form.

## Planned changes

- Audit comment skipping in `findCSSVarFunctionOpen`, `removeCSSComments`, `splitCSSVarArguments`, and `resolveCSSVariablesWithCycle`.
- Add positive tests for comments between the `var` identifier and opening parenthesis, within a custom-property name token, and around the top-level comma.
- Add a regression for `var(--missing,)` confirming an empty fallback is a valid empty substitution rather than a malformed function.
- Add a negative/control case ensuring comment-like text inside quoted strings is preserved and does not become a dependency.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused test demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 454.

## Progress

- [ ] Audit comment handling and empty fallback behavior.
- [ ] Add comment-boundary and empty-fallback tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
