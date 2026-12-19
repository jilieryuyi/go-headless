# Stage 623 — Wildcard and empty namespace nth-child filters

**Status: PLANNED**

## Objective
Verify wildcard-namespace and explicit no-namespace attribute selectors remain distinct and correctly counted inside nested forgiving filters used by `:nth-child()`, including evaluation through `:has()`.

## Plan
- [ ] Add colocated tests in root `css_test.go` with sibling elements carrying wildcard, named, and no-namespace attributes.
- [ ] Cover `*|attr` and `|attr` inside nested `:is()` filters.
- [ ] Assert the first matching sibling is selected for each namespace mode.
- [ ] Exercise the wildcard filter inside `:has()` and verify parse/serialize/parse stability.
- [ ] Assert specificity and computed-style cascade remain stable.
- [ ] Change production behavior only if a reproducible namespace matching defect is demonstrated.
- [ ] Run focused/full Go tests, vet, and exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 624.

## Constraints
- Work directly on `main`.
- Keep CSS tests in root `css_test.go`.
- Archive progress in this record, aggregate plan, and roadmap.
