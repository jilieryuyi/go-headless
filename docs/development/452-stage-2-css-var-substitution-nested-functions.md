# Stage 452 — CSS var() substitution inside nested functions

## Goal

Verify variable substitution correctly finds function boundaries and splits fallback arguments when `var()` appears inside nested CSS functions containing their own commas and delimiters.

## Planned changes

- Audit `findCSSFunctionEnd`, `splitCSSVarArguments`, and the main resolver loop for nested function and block handling.
- Add custom-property regression cases with `var()` inside nested functions, nested comma-separated fallback arguments, and bracketed/function content.
- Assert only top-level `var()` argument commas split name from fallback; commas inside nested functions remain part of fallback payload.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression exposes a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 453.

## Progress

- [ ] Audit nested function boundary and fallback splitting.
- [ ] Add nested-function substitution regression tests in root `css_test.go`.
- [ ] Fix implementation only if a regression demonstrates a defect.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
