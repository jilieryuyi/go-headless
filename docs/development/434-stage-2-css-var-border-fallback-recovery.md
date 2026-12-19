# Stage 434 — CSS variable-backed border shorthand fallback and invalid substitution recovery

## Goal

Verify that failed custom-property substitution and invalid substituted border values do not generate partial border-width longhands, while valid fallback substitutions still expand conservatively.

## Planned changes

- Cover unresolved variable without fallback.
- Cover valid fallback containing exactly one supported width.
- Cover fallback containing multiple width candidates.
- Ensure invalid/ambiguous cases do not synthesize width longhands.
- Keep tests in root `css_test.go`; fix only demonstrated defects.
- Track Go CI and CSS fuzz independently. CI does not block Stage 435.

## Progress

- [x] Stages 426–433 cover width token recognition, ambiguity, and cascade boundaries.
- [x] Add `TestCSSVarBorderShorthandFallbackExpansionBoundaries` in root `css_test.go` (`ad50d83`), covering unresolved variables, valid single-width fallback, ambiguous multiple-width fallback, nested valid fallback, and preservation of an independent width longhand.
- [x] Source review indicates the existing variable resolver feeds substituted fallback values through the same conservative shorthand expansion path; no implementation change was needed.
- [ ] Go CI for the test commit is pending/awaiting latest Actions listing. Local Go tests/vet have not been run. CI does not block Stage 435.

## Status

IMPLEMENTED; VALIDATION PENDING.
