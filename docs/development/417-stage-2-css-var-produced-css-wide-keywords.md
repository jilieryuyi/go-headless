# Stage 417 — CSS-wide keywords produced by var() substitution

## Goal

Verify that CSS-wide keyword strings produced by variable substitution remain ordinary substituted component values and invalidate the declaration at computed-value time, rather than retroactively acquiring `inherit`, `initial`, or `unset` semantics.

## Planned changes

- Build keyword-like values through concatenation of custom properties so the source custom property itself is valid.
- Cover longhand declarations and shorthand declarations.
- Verify inherited parent values are not accidentally applied by a substituted `inherit`.
- Verify a substituted keyword does not expand a shorthand or override independently declared longhands.
- Keep tests in root `css_test.go`; modify implementation only if tests prove a behavior gap.

## Progress

- [x] Stage 416 added computed-style tests for variable-backed shorthand validity and cascade order.
- [x] Existing `TestCSSWideKeywordsFromVarSubstitutionAreNotReinterpreted` already covers fallback-produced `inherit`, `initial`, and `unset` in inherited longhands and custom properties.
- [x] Add `TestCSSVarConcatenatedWideKeywordDoesNotGainKeywordSemantics` in root `css_test.go` (`811ee6d`) to construct `inherit` from two custom properties and verify it does not inherit a non-inherited margin longhand through either direct longhand or shorthand declaration.
- [x] Current computed-value handling already rejects substituted CSS-wide keyword strings; no implementation change was justified.
- [ ] Go CI [50421588195](https://github.com/jilieryuyi/go-headless/actions/runs/50421588195) and CSS fuzz [50421588160](https://github.com/jilieryuyi/go-headless/actions/runs/50421588160) are queued for test commit `811ee6d`. Local Go tests/vet have not been run. CI does not block Stage 418.

## Status

IMPLEMENTED; VALIDATION PENDING.
