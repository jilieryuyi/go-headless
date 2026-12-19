# Stage 601 — Attribute Unicode name round-trips

## Goal
Verify attribute selector parsing and canonical serialization preserve non-ASCII identifier code points and exact attribute-name identity.

## Scope
- Literal non-ASCII names.
- Combining marks and astral Unicode characters.
- Equivalent hexadecimal CSS escapes with optional terminator whitespace.
- Matching, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [ ] Add colocated Unicode attribute-name round-trip matrix tests.
- [ ] Verify literal and escaped spellings decode to the same identifier.
- [ ] Verify exact DOM matching, specificity, and computed-style results.
- [ ] Correct production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI; failures or queue delays do not block Stage 602.

## Acceptance
- Unicode identifier code points survive parse/serialize/parse without alteration.
- Escaped and literal equivalent names match the same attribute.
- Similar-looking but distinct Unicode names remain distinct.
- Specificity and computed-style winners remain stable.

## Status
PLANNED.
