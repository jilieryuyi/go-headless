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
- [ ] Add fallback-resolution regressions for variable-backed `border`.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
