# Stage 478 — Preserve computed custom-property values across inheritance boundaries

## Goal

Exercise the interaction between CSS bad-string recovery, var() substitution, custom-property computed values, and inheritance. A custom property is resolved where it is declared; descendants inherit that computed token stream even if they override a dependency used by the ancestor.

## Planned changes

- Add an ancestor/child/grandchild fixture where a custom-property value contains a bad string terminated by LF/CR/form-feed followed by a var() reference.
- Verify the parent resolves the reference using its own custom-property environment.
- Override the referenced property on a child and verify the inherited custom property does not get re-evaluated against the child's override.
- Verify a grandchild continues inheriting the ancestor's computed custom-property value.
- Add an independent local override to prove ordinary descendant computation remains isolated.
- Keep tests in root `css_test.go`; modify implementation only if the end-to-end behavior is incorrect.
- Record exact CI state; CI does not block Stage 479.

## Progress

- [ ] Add end-to-end computed-value/inheritance regression coverage in root `css_test.go`.
- [ ] Verify LF/CR/form-feed behavior survives declaration parsing and computed style.
- [ ] Fix implementation only if a focused regression demonstrates incorrect inheritance or re-resolution.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
