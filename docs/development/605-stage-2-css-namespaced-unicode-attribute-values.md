# Stage 605 — Namespaced Unicode attribute value round-trips

**Status: PLANNED**

## Objective
Extend namespace-qualified attribute selector round-trip coverage from Unicode local names to Unicode attribute values. Keep all CSS tests in root `css_test.go`.

## Plan
- [ ] Audit namespaced attribute matching and CSS string escape serialization.
- [ ] Add a colocated test covering literal and hexadecimal-escaped Latin, CJK, combining-mark, astral, and replacement-rune values on a namespaced attribute.
- [ ] Assert original and parse/serialize/parse selectors match the same namespaced attribute.
- [ ] Assert specificity and computed-style cascade remain stable.
- [ ] Change production code only if a reproducible defect is demonstrated.
- [ ] Record focused/full tests, vet, and exact-head Go/CSS Fuzz CI status; CI failure or queue delay must not block Stage 606.

## Constraints
- Target `main` directly.
- Keep CSS tests together in root `css_test.go`.
- Update the aggregate plan and roadmap as progress changes.
