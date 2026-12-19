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

- [x] Audit `resolveCSSVariablesWithCycle`: fallback branches are evaluated recursively only when the primary reference is unresolved; successful primary references short-circuit fallback evaluation.
- [x] Add `TestCSSNestedVarFallbackInvalidityAndRecovery` in root `css_test.go`, covering invalid nested fallback inheritance, deeper fallback recovery, and an unused invalid fallback branch.
- [x] No implementation change indicated by audit; recursive fallback handling and short-circuiting already implement the expected behavior.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `11ede550aa5247626e145a52b8d44f9912dfa136` checked; workflow runs: no workflow runs returned yet.

## Status

IMPLEMENTED; VALIDATION PENDING.
