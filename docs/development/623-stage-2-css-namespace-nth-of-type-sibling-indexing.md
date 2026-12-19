# Stage 623 — Namespace-aware nth-of-type sibling indexing

**Status: PLANNED**

## Goal
Lock down CSS type identity for `:nth-of-type()` and `:nth-last-of-type()`: sibling counting must use the element's expanded type (namespace URI plus local name), not only its local name.

## Plan
- [ ] Add focused namespace-aware forward and reverse sibling-index tests in root `css_test.go`.
- [ ] Include mixed namespaces with identical local names and different local names in one sibling list.
- [ ] Cover direct matching and a nested `:has()` selector.
- [ ] Assert specificity and parse/serialize/parse stability.
- [ ] Assert computed-style application after round-trip.
- [ ] Run focused/full Go tests and vet where available; inspect exact-head Go and CSS Fuzz CI.
- [ ] Update this record, the development plan, and `docs/roadmap.md` with results and CI snapshot.

## File placement
- `css_test.go` — keep CSS selector tests together in the root module.
- `docs/development/623-stage-2-css-namespace-nth-of-type-sibling-indexing.md` — this stage record.

## Validation policy
CI failures and queue delays are recorded but do not block the next development stage.
