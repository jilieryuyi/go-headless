# Stage 437 — CSS variable-backed border shorthand keyword boundary regression matrix

## Goal

Consolidate edge-case coverage for border shorthand token classification so width extraction remains stable across whitespace, ordering, and variable fallback combinations.

## Planned changes

- Add a compact table-driven regression matrix for one valid width and multiple invalid width candidates.
- Include named widths, unitless zero, supported pixel widths, and CSS-wide keyword blockers.
- Confirm all cases behave consistently after variable substitution.
- Keep tests in root `css_test.go`; avoid duplicating existing focused regression coverage where practical.
- Track Go CI and CSS fuzz independently. CI does not block Stage 438.

## Progress

- [x] Stages 426–436 cover border width tokens, ambiguity, fallback, cascade, and CSS-wide keywords.
- [ ] Inspect existing tests for matrix gaps and add only non-duplicative cases.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
