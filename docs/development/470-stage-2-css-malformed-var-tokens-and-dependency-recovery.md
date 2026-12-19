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

- [ ] Audit malformed-token behavior in dependency extraction and runtime substitution.
- [ ] Add unterminated-function, dependent-fallback, independent-reference, and quoted-string regression cases in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
