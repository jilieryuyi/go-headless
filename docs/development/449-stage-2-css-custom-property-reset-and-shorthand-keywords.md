# Stage 449 — CSS custom-property reset semantics and shorthand keyword substitution

## Goal

Lock down the boundary between authored CSS-wide keywords and values produced by var() substitution, especially for custom-property inheritance and shorthand invalidation.

## Planned changes

- Verify custom-property `initial`, `inherit`, and `unset` through multiple ancestor levels, including absent initial custom properties and descendants consuming fallback values.
- Verify CSS-wide keyword text produced by `var()` remains ordinary substituted component data and does not gain retroactive CSS-wide semantics.
- Verify variable-backed shorthands that substitute CSS-wide keyword tokens invalidate their affected longhands with unset behavior, while importance and later longhand cascade remain respected.
- Add focused tests in root `css_test.go`; change `css.go` only if a reproducible test demonstrates incorrect behavior.
- CI failures or queueing do not block Stage 450.

## Progress

- [x] Audit current custom-property inheritance snapshots, CSS-wide keyword application, and var()-backed shorthand expansion.
- [x] Add `TestCSSCustomPropertyWideKeywordsAcrossInheritanceLevels` for custom-property `initial`, `inherit`, and `unset` over multiple ancestor levels, including fallback consumption after initial reset.
- [x] Add `TestCSSVarSubstitutedWideKeywordsDoNotGainAuthoredSemantics`; keyword tokens are produced through a missing-reference fallback so the test exercises literal substituted component data rather than authored custom-property-wide declarations.
- [x] Add `TestCSSVarSubstitutedWideKeywordShorthandRespectsCascade` for invalid shorthand unset behavior, important-vs-normal declarations, and later important longhand override.
- [x] Audit of `computeNodeStyleCached`, `applyCSSWideValue`, and shorthand candidate expansion found behavior consistent with these cases; no implementation change was justified by static review alone.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact test-head CI for `e2ddc21cea0832bcfe1b73a9377b690b58123ab2`: [Go 50426628722](https://github.com/jilieryuyi/go-headless/actions/runs/50426628722) queued; [CSS fuzz 50426628698](https://github.com/jilieryuyi/go-headless/actions/runs/50426628698) queued. CI does not block Stage 450.

## Status

IMPLEMENTED; VALIDATION PENDING.
