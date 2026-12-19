# Stage 611 — Escaped selector identifiers through functional round-trips

**Status: PLANNED**

## Objective
Lock in canonical serialization for identifiers containing selector punctuation when nested inside functional pseudo-classes, especially `:has()`, `:is()`, and `:not()`.

## Context
Stage 610 extended `serializeCSSSelectorPart` to turn internal punctuation markers back into CSS escapes. This stage adds direct end-to-end regression coverage for the complete marker set so escaped identifier characters are not reinterpreted as selector syntax during nested serialization.

## Plan
- [ ] Add colocated tests in root `css_test.go` for escaped colon, parentheses, hash, brackets, dot, comma, combinators, slash, and asterisk inside class identifiers.
- [ ] Exercise nested `:has()` and functional selector serialization with parse/serialize/parse matching.
- [ ] Assert specificity and computed-style cascade remain stable.
- [ ] Change production behavior only if a reproducible marker/serialization defect is demonstrated.
- [ ] Run focused/full Go tests, vet, and exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 612.

## Constraints
- Work directly on `main`.
- Keep CSS tests together in root `css_test.go`.
- Archive progress in this stage record, aggregate plan, and roadmap.
