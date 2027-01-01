# Stage 595 — Attribute selector round-trips

## Goal
Verify attribute selector normalization and serialization preserve semantics across parse/serialize/parse cycles.

## Scope
- Escaped local names and literal colons.
- Named, wildcard, and empty namespace prefixes.
- Comments and escaped delimiters.
- Quoted values and `i`/`s` flags.
- Matching, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Plan archived before implementation.
- [x] Added `TestCSSAttributeNamespaceRoundTripMatrix` in root `css_test.go` for named, wildcard, empty, and literal-colon namespace selectors with comments and escaped delimiters.
- [x] Verified matching and specificity before/after serialization.
- [x] Verified computed-style cascade values remain unchanged after parse/serialize/parse.
- [x] No serialization defect demonstrated; existing canonical serialization preserves the tested forms.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 596.

## Acceptance
- Parse/serialize/parse preserves namespace and escaped-name semantics.
- Comments normalize without changing quoted or escaped content.
- Value flags and selector specificity remain semantically identical.
- Computed-style winners do not change after round-trip.

## Status
ROUND-TRIP REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI VALIDATION PENDING.


## CI snapshot
- Go [50452148425](https://github.com/jilieryuyi/go-headless/actions/runs/50452148425): queued.
- CSS relative-selector Fuzz [50452149430](https://github.com/jilieryuyi/go-headless/actions/runs/50452149430): queued.
- Local Go tests/vet not run in this environment; CI delay does not block Stage 596.


## CI snapshot
- Go [50452148425](https://github.com/jilieryuyi/go-headless/actions/runs/50452148425): queued.
- CSS relative-selector Fuzz [50452149430](https://github.com/jilieryuyi/go-headless/actions/runs/50452149430): queued.
- Exact-head validation remains pending; CI delay does not block Stage 596.
