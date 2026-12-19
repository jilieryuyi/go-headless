# Stage 616 — Repeated CSS selector serialization idempotence

**Status: PLANNED**

## Objective
Verify repeated parse/serialize cycles converge to a stable selector representation for escaped identifiers, attribute names/values, and nested functional selectors.

## Plan
- [ ] Add colocated tests in root `css_test.go` for escaped class punctuation and escaped attribute name/value tokens.
- [ ] Exercise direct selectors and nested `:has()` / `:is()` combinations.
- [ ] Run at least three parse/serialize cycles and assert serialized output stabilizes after the first canonicalization.
- [ ] Assert matching, specificity, and computed-style cascade remain unchanged across cycles.
- [ ] Change production behavior only if a reproducible idempotence defect is demonstrated.
- [ ] Run focused/full Go tests, vet, and exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 617.

## Constraints
- Work directly on `main`.
- Keep CSS tests together in root `css_test.go`.
- Archive progress in this record, the aggregate plan, and roadmap.
