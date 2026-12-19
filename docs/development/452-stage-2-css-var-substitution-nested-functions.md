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

- [x] Audit `findCSSFunctionEnd` and `splitCSSVarArguments`: both use typed delimiter stacks, preserving commas inside nested function and bracket/brace blocks.
- [x] Add `TestCSSVarSubstitutionInsideNestedFunctionsPreservesCommas` in root `css_test.go`, covering nested functions, nested `var()` calls, and comma-containing bracket/brace payloads.
- [x] No implementation change justified by static audit; existing typed-stack handling matches the new regression cases.
- [ ] Focused/full tests and `go vet` not independently run through the available GitHub connector.
- [x] Test commit `c202c3c9ca89e6a0c81dec2f8b294350b7fe13d2` checked; [Go 50427064363](https://github.com/jilieryuyi/go-headless/actions/runs/50427064363) queued and [CSS fuzz 50427064322](https://github.com/jilieryuyi/go-headless/actions/runs/50427064322) in progress.

## Status

IMPLEMENTED; VALIDATION PENDING.
