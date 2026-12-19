# Stage 453 — CSS var() comments and empty fallback token handling

## Goal

Cover comment-token handling at the boundaries of `var()` function identifiers, custom-property names, and fallback arguments, including the valid empty-fallback form.

## Planned changes

- Audit comment skipping in `findCSSVarFunctionOpen`, `removeCSSComments`, `splitCSSVarArguments`, and `resolveCSSVariablesWithCycle`.
- Add positive tests for comments between the `var` identifier and opening parenthesis, within a custom-property name token, and around the top-level comma.
- Add a regression for `var(--missing,)` confirming an empty fallback is a valid empty substitution rather than a malformed function.
- Add a negative/control case ensuring comment-like text inside quoted strings is preserved and does not become a dependency.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused test demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 454.

## Progress

- [x] Audit `findCSSVarFunctionOpen`, `removeCSSComments`, `splitCSSVarArguments`, and `resolveCSSVariablesWithCycle`: comment tokens are skipped at function/name/fallback boundaries; the top-level comma distinguishes an empty fallback.
- [x] Add `TestCSSVarCommentsAndEmptyFallback` in root `css_test.go`, covering comments between `var` and `(`, within a custom-property name, around the comma, an empty fallback, and quoted comment-like text.
- [x] No implementation change indicated by audit; existing comment removal and fallback splitting support the covered forms.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `3094444e28c355f24e9c879286f572884cc30b83` checked; workflow runs: CSS has relative-selector fuzz queued [50427189657](https://github.com/jilieryuyi/go-headless/actions/runs/50427189657); Go queued [50427189606](https://github.com/jilieryuyi/go-headless/actions/runs/50427189606).

## Status

IMPLEMENTED; VALIDATION PENDING.
