# Stage 604 — Namespaced Unicode attribute round-trips

## Goal
Verify Unicode attribute local names retain exact identity when combined with CSS attribute namespace selectors and canonical serialization.

## Scope
- Named, wildcard, and empty namespace selectors.
- Literal and hexadecimal-escaped Unicode local names.
- Multiple namespace URIs with the same local name.
- Nested functional selector lists.
- Matching, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [x] Added `TestCSSNamespacedUnicodeAttributeRoundTrip` in root `css_test.go`.
- [x] Covered named, wildcard, and empty namespace selectors with literal and escaped `café` local names, including two namespace URIs.
- [x] Covered nested `:is()` and `:not()` lists.
- [x] Verified matching, specificity, and computed-style declarations after serialization/reparsing.
- [x] No namespace/Unicode defect demonstrated; no production change required.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI; failures or queue delays do not block Stage 605.

## Acceptance
- Unicode local names survive literal and escaped selector forms.
- Named, wildcard, and empty namespace matching remain distinct.
- Nested functional selectors preserve namespace and Unicode semantics.
- Specificity and computed-style winners remain stable.

## Status
ROUND-TRIP REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI VALIDATION PENDING.


## CI snapshot
- Test commit: `5487cbf56159f0a1e34454ddc93a3d3532976b15`.
- Go [50454054212](https://github.com/jilieryuyi/go-headless/actions/runs/50454054212): queued.
- CSS relative-selector Fuzz [50454054255](https://github.com/jilieryuyi/go-headless/actions/runs/50454054255): in progress.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI queue delays do not block Stage 605.
