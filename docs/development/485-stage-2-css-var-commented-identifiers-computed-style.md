# Stage 485 — Exercise comment-elided var identifiers through computed styles

## Goal

Verify that the comment-elided and escaped `var()` function identifiers work through the full stylesheet parsing and computed-style pipeline, not only through direct scanner and substitution helpers.

## Planned changes

- Add a computed-style integration test with custom properties and declarations using `v/**/ar`, `v\\61/**/r`, and `v/**/\\61r`.
- Assert computed values for multiple properties and include a nested fallback reference.
- Confirm dependency/cycle discovery still recognizes nested fallback references when function identifiers contain comments and escapes.
- Fix any integration-only mismatch found; keep CSS implementation and tests in root `css.go` / `css_test.go`.
- Record focused/full tests, vet, and exact-head CI independently; CI does not block Stage 486.

## Progress

- [x] Added `TestCSSComputedStyleResolvesCommentedAndEscapedVarFunctionIdentifiers` covering `v/**/ar`, `v\\61/**/r`, `v/**/\\61r`, and a nested fallback through stylesheet parsing and `ComputedStyle`.
- [x] Added `TestCSSCustomPropertyCycleGraphFindsCommentedEscapedNestedVarIdentifiers` to verify nested dependency references and cycle edges.
- [x] No implementation mismatch was exposed by the integration coverage; the shared scanner changes from Stage 483 are exercised end-to-end.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Go [50431959255](https://github.com/jilieryuyi/go-headless/actions/runs/50431959255) remains queued on exact implementation/test head `66c28050d72e0ff586ebbcb51267bea8408f73a6`.
- [x] CSS fuzz [50431959317](https://github.com/jilieryuyi/go-headless/actions/runs/50431959317) passed on that exact head.

## Status

IMPLEMENTED; VALIDATION PENDING.
