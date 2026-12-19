# Stage 451 — CSS var() escaped identifiers and token-boundary safety

## Goal

Extend CSS variable substitution regression coverage for escaped spellings of the `var()` function and custom-property names, while ensuring lookalike identifiers and quoted text are not interpreted as variable functions.

## Planned changes

- Audit `findCSSVarFunctionOpen`, `decodeCSSCustomPropertyName`, and `resolveCSSVariablesWithCycle` for identifier-boundary and escape handling.
- Add focused tests for an escaped `var()` function identifier and an escaped custom-property reference resolving to a normal declaration.
- Add negative cases for a longer identifier ending in `var(` and quoted text containing `var(...)`; these must remain literal custom-property values.
- Keep all CSS tests in root `css_test.go`; change `css.go` only if a focused test exposes a defect.
- Run focused/full tests and `go vet` where execution is available; record exact test-head CI.
- CI failures or pending runs do not block Stage 452.

## Progress

- [ ] Audit escape decoding and function-token boundaries.
- [ ] Add focused positive and negative regression tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
