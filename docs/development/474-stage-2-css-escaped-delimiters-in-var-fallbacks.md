# Stage 474 — Escaped closing delimiters in var() fallback scanning

## Goal

Verify that escaped closing delimiters, including hexadecimal CSS escapes with optional terminating whitespace, remain part of the fallback token and cannot prematurely terminate nested or outer var() functions.

## Planned changes

- Audit escape consumption in `findCSSFunctionEnd` and `resolveCSSVariablesWithCycle`.
- Add direct function-end cases for escaped ')' and a hexadecimal escape that represents ')'.
- Add an end-to-end custom-property fallback case for both escape forms and verify the original escaped token payload is preserved through substitution.
- Keep tests in root `css_test.go`; modify implementation only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 475.

## Progress

- [ ] Audit escaped delimiter handling in function-boundary scanning and substitution.
- [ ] Add direct scanner and computed-value regression tests in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
