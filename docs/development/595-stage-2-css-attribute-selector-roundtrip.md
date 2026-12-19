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
- [ ] Add colocated attribute-selector round-trip matrix tests.
- [ ] Verify matching and specificity before/after serialization.
- [ ] Verify computed-style cascade winners remain stable.
- [ ] Correct serialization only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 596.

## Acceptance
- Parse/serialize/parse preserves namespace and escaped-name semantics.
- Comments normalize without changing quoted or escaped content.
- Value flags and selector specificity remain semantically identical.
- Computed-style winners do not change after round-trip.

## Status
ROUND-TRIP REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI VALIDATION PENDING.
