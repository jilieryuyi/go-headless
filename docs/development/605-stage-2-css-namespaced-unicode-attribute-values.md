# Stage 605 — Namespaced Unicode attribute value round-trips

**Status: IMPLEMENTED; VALIDATION PENDING**

## Objective
Extend namespace-qualified attribute selector round-trip coverage from Unicode local names to Unicode attribute values. Keep all CSS tests in root `css_test.go`.

## Plan
- [x] Audited namespaced attribute matching and CSS string escape serialization.
- [x] Added `TestCSSNamespacedUnicodeAttributeValueRoundTrip` in root `css_test.go`, covering literal and hexadecimal-escaped Latin, CJK, combining-mark, astral, and replacement-rune values on a namespaced attribute.
- [x] Asserted original and parse/serialize/parse selectors match the same namespaced attribute, including a nested `:is()` selector.
- [x] Asserted specificity and computed-style cascade remain stable after round-trip.
- [x] No production defect was demonstrated; no production code change was needed.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go/CSS Fuzz CI for commit `15dfeb9ba20feb55a29e9a9da1606044f76ad571`. The commit-specific workflow query returned no runs and combined status has no completed checks at inspection; CI does not block Stage 606.

## Constraints
- Target `main` directly.
- Keep CSS tests together in root `css_test.go`.
- Update the aggregate plan and roadmap as progress changes.


## CI snapshot
- Test commit: `15dfeb9ba20feb55a29e9a9da1606044f76ad571`.
- Go [50454200206](https://github.com/jilieryuyi/go-headless/actions/runs/50454200206): queued.
- CSS relative-selector Fuzz [50454200256](https://github.com/jilieryuyi/go-headless/actions/runs/50454200256): in progress.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI queue delays do not block Stage 606.
