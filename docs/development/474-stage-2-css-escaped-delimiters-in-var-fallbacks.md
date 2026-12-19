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

- [x] Audit `findCSSFunctionEnd` and `resolveCSSVariablesWithCycle`: both consume CSS escapes before treating the escaped byte as structural syntax.
- [x] Add `TestCSSFunctionEndSkipsEscapedClosingDelimiters` and `TestCSSVarFallbackPreservesEscapedClosingDelimiters` in root `css_test.go`.
- [x] No implementation change required; current escape consumption skips both simple escaped ')' and hexadecimal `\29 ` sequences.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `54b60881fdb8f2daef061db1f14a472035e45fb4` checked; workflow runs: CSS has relative-selector fuzz queued [50429334658](https://github.com/jilieryuyi/go-headless/actions/runs/50429334658); Go queued [50429334771](https://github.com/jilieryuyi/go-headless/actions/runs/50429334771).

## Status

IMPLEMENTED; VALIDATION PENDING.
