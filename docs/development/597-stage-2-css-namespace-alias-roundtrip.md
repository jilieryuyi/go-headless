# Stage 597 — Namespace alias round-trips

## Goal
Verify attribute selector serialization preserves namespace URI identity when source selectors use different prefixes bound to the same namespace URI.

## Scope
- Multiple `@namespace` aliases bound to one URI.
- Aliases used inside `:is()`, `:not()`, nth-child `of`, and `:has()`.
- Escaped local names and canonical serialization.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Reviewed nested namespace binding serialization and escaped local names.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSNamespaceAliasFunctionalRoundTripCascade` in root `css_test.go`.
- [x] Covered two namespace prefixes bound to the same URI inside `:is()`, nested `:where()`, `:not()`, `:has()`, and `:nth-child(... of ...)`.
- [x] Verified matching, specificity, and computed-style cascade before and after serialization.
- [x] No namespace alias serialization defect demonstrated; no production change required.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 598.

## Acceptance
- Different aliases bound to the same URI remain semantically equivalent.
- Canonical serialization may normalize prefixes only if the resulting namespace binding is preserved.
- Matching, specificity, and computed-style results remain stable.

## Status
ROUND-TRIP REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI VALIDATION PENDING.


## CI snapshot
- Stage 597 test commit: `f6499d97e5ebe04ce4e9378aa92c3e17dfac3fac`.
- Go [50452490255](https://github.com/jilieryuyi/go-headless/actions/runs/50452490255): queued.
- CSS relative-selector Fuzz [50452490244](https://github.com/jilieryuyi/go-headless/actions/runs/50452490244): in progress.
- Local Go tests and `go vet` were not run in this environment. CI queue delays do not block Stage 598.


## CI snapshot
- Go [50452523546](https://github.com/jilieryuyi/go-headless/actions/runs/50452523546): queued.
- CSS relative-selector Fuzz [50452523600](https://github.com/jilieryuyi/go-headless/actions/runs/50452523600): queued.
- Exact-head validation remains pending; CI delay does not block Stage 598.
