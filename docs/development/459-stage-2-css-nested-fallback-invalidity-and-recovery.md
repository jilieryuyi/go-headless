# Stage 459 — Nested var() fallback invalidity and recovery

## Goal

Verify nested fallback evaluation: an invalid nested fallback makes the enclosing custom-property value invalid, a deeper valid fallback recovers it, and unused fallback branches do not invalidate a successful primary reference.

## Planned changes

- Audit recursive fallback evaluation in `resolveCSSVariablesWithCycle`.
- Add a parent/child regression where an outer missing reference falls back to another missing reference with no fallback; the local custom property must become invalid and inherit the parent's computed value.
- Add a deeper nested fallback that resolves successfully and overrides the inherited value.
- Add a primary-reference success case with an invalid nested fallback branch that must remain unevaluated.
- Verify ordinary-property consumers observe the resulting inherited/resolved values.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 460.

## Progress

- [ ] Audit recursive fallback evaluation and short-circuit behavior.
- [ ] Add nested-invalid, nested-recovery, and unused-fallback tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
