# Stage 470 — Malformed var() tokens and custom-property dependency recovery

## Goal

Verify malformed or unterminated var() function tokens do not create spurious dependency-graph cycles, while computed-value invalidity still propagates correctly to dependent custom properties and allows their own valid fallback branches to recover.

## Planned changes

- Audit `findCSSVarFunctionOpen`, `findCSSFunctionEnd`, `cssCustomPropertyReferences`, and `resolveCSSVariablesWithCycle` behavior for unterminated or malformed var() tokens.
- Add a malformed custom-property value with an unterminated var() token and a dependent property with a valid fallback; verify invalidity and fallback recovery are distinct from cycle invalidation.
- Add an independent valid custom-property reference to ensure malformed syntax does not poison unrelated dependency graph components.
- Add malformed var()-looking text inside a quoted string as a control.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 471.

## Progress

- [x] Audit `cssCustomPropertyReferences` and `resolveCSSVariablesWithCycle`: dependency extraction stops when a function has no matching close delimiter; runtime substitution rejects the malformed token as invalid. The two paths do not invent a cycle edge.
- [x] Add `TestCSSMalformedVarTokensDoNotCreateDependencyCycles` in root `css_test.go`, covering an unterminated var() token, inherited-value restoration, a dependent fallback, an independent valid reference, and malformed var()-looking text inside a quoted string.
- [x] No implementation change indicated by source audit; malformed syntax invalidates the declaration without manufacturing dependency edges.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `326efbfac126b6dc0eb96663e384e95d7bee57c1` checked; workflow runs: Go queued [50428850102](https://github.com/jilieryuyi/go-headless/actions/runs/50428850102); CSS has relative-selector fuzz queued [50428850055](https://github.com/jilieryuyi/go-headless/actions/runs/50428850055).

## Status

IMPLEMENTED; VALIDATION PENDING.
