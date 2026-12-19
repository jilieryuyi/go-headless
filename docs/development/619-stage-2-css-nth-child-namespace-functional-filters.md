# Stage 619 — Namespace-aware nth-child functional filters

**Status: PLANNED**

## Objective
Verify namespace-qualified attribute selectors retain their prefix bindings when nested inside forgiving functional selector lists used by the `of S` filter of `:nth-child()` and when evaluated through `:has()`.

## Plan
- [ ] Add colocated tests in root `css_test.go` with namespace-qualified attributes in nested `:is()` and `:where()` filters.
- [ ] Exercise direct `:nth-child()` matching and the same filter nested in `:has()`.
- [ ] Serialize and reparse the stylesheet and assert matching remains stable.
- [ ] Assert specificity and computed-style cascade, including `:where()` zero specificity.
- [ ] Change production behavior only if a reproducible namespace propagation defect is demonstrated.
- [ ] Run focused/full Go tests, vet, and exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 620.

## Constraints
- Work directly on `main`.
- Keep CSS tests in root `css_test.go`.
- Archive progress in this record, aggregate plan, and roadmap.
