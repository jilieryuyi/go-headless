# Stage 623 — Namespace-aware nth-of-type sibling indexing

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Lock down CSS type identity for `:nth-of-type()` and `:nth-last-of-type()`: sibling counting must use the element's expanded type (namespace URI plus local name), not only its local name.

## Plan
- [x] Added `TestCSSNamespaceNthOfTypeSiblingIndex` in root `css_test.go`.
- [x] Mixed SVG/MathML namespaces with identical `rect` local names and a different SVG local name.
- [x] Covered direct `:nth-of-type()` / `:nth-last-of-type()` matching and nested `:has()`.
- [x] Asserted specificity and parse/serialize/parse stability.
- [x] Asserted computed-style application after round-trip.
- [ ] Run focused/full Go tests and vet where available; inspect exact-head Go and CSS Fuzz CI.
- [x] Updated this record, the development plan, and `docs/roadmap.md` with implementation progress; CI snapshot follows.

## File placement
- `css_test.go` — keep CSS selector tests together in the root module.
- `docs/development/623-stage-2-css-namespace-nth-of-type-sibling-indexing.md` — this stage record.

## Implementation
- Test commit: `cd95558206719ad4813e48bd3fbd5841e35cde1a`.
- No production change was required; current matcher compares namespace URI and local name for of-type counting.

## Validation policy
CI failures and queue delays are recorded but do not block the next development stage.
