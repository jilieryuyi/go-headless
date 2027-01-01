# Stage 619 — Namespace-aware nth-child functional filters

**Status: IMPLEMENTED; CI FIX APPLIED; VALIDATION PENDING**

## Objective
Verify namespace-qualified attribute selectors retain their prefix bindings when nested inside forgiving functional selector lists used by the `of S` filter of `:nth-child()` and when evaluated through `:has()`.

## Changes
- Added namespace-aware regression coverage in root `css_test.go`, including `TestCSSNthChildNamespaceAwareFunctionalFiltersRoundTrip` and `TestCSSNamespaceNthChildFunctionalFiltersRoundTrip`.
- Covered nested `:is()` and `:where()` filters containing namespace-qualified attributes.
- Exercised direct `:nth-child()` matching and the same filters nested in `:has()`.
- Asserted namespace binding survives parse/serialize/parse, matching, specificity, and computed-style cascade.
- CI exposed an unused loop index in the new test; corrected it to `_` in follow-up commit `9f001be098be1522aa7f855407a9cd31fa457df7`.

## Files
- `css_test.go` — CSS selector tests remain colocated.

## Validation
- Initial test commit: `a2b9d8fee243a79622753bd90f0a34382ccf4b10`.
- CI fix commit: `9f001be098be1522aa7f855407a9cd31fa457df7`.
- Initial CSS Fuzz run [50456758957](https://github.com/jilieryuyi/go-headless/actions/runs/50456758957) failed at compile time because of the unused index; the test source has been corrected.
- Re-run exact-head Go and CSS Fuzz status after the fix: pending.
- CI failure or queue delay does not block Stage 622.

## Handoff
Continue with the next CSS namespace/selector boundary while the corrected exact-head CI runs.
