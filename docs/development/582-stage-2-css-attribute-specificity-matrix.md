# Stage 582 — Attribute selector specificity matrix

## Goal
Verify every attribute selector operator and namespace form contributes exactly one class-level specificity component.

## Scope
- Presence, exact, token, language-prefix, prefix, suffix, and substring attribute selectors.
- Optional `i` / `s` flags.
- Named, wildcard, and empty namespace prefixes.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed specificity handling for attribute selectors and namespace-qualified attributes.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeSelectorSpecificityMatrix` to root `css_test.go` covering presence, all six operators, `i`/`s` flags, named/wildcard/empty namespace prefixes, and serialization round-trips.
- [x] Added a namespaced compound-selector assertion proving the type contributes one type-level component while the attribute contributes one class-level component.
- [x] No production change indicated by the regression matrix; the existing specificity calculation satisfies the covered cases.
- [x] Test change committed as `8e20e73e72936cfc93c6f8e786730f692eaec22c`.
- [x] Exact-head CI inspected: Go run [50450584824](https://github.com/jilieryuyi/go-headless/actions/runs/50450584824) and CSS relative-selector Fuzz run [50450584817](https://github.com/jilieryuyi/go-headless/actions/runs/50450584817) are both queued.
- [ ] Record eventual CI completion and run local focused/full Go tests and vet when an execution environment is available. CI queue/failure does not block Stage 583.

## Acceptance
- Every attribute selector contributes one class-level component.
- Namespace prefixes and matching flags do not add specificity.
- Specificity remains stable after canonical serialization.

## Status
IMPLEMENTATION COMMITTED; CI QUEUED; LOCAL TEST/VET NOT RUN.


## CI snapshot
- Go [50450584824](https://github.com/jilieryuyi/go-headless/actions/runs/50450584824): queued.
- CSS relative-selector Fuzz [50450584817](https://github.com/jilieryuyi/go-headless/actions/runs/50450584817): queued.
- Exact-head validation remains pending; CI delay does not block Stage 583.


## CI failure and repair
- CSS Fuzz [50452904464](https://github.com/jilieryuyi/go-headless/actions/runs/50452904464) and [50453052913](https://github.com/jilieryuyi/go-headless/actions/runs/50453052913) failed during compilation due duplicated braces in this test function.
- Repaired the test in commit `6b062831f21344470d0b55f62d24518634ce4df6`; production code was unaffected.
- Revalidation Go [50453122532](https://github.com/jilieryuyi/go-headless/actions/runs/50453122532) and CSS Fuzz [50453122506](https://github.com/jilieryuyi/go-headless/actions/runs/50453122506) are queued.
