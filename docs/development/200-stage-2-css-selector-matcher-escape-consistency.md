# Stage 200 — CSS selector matcher escape consistency

## Goal

Ensure selector parsing/normalization, DOM matching, and specificity calculation interpret escaped identifier punctuation consistently.

## Plan and progress

- [ ] Audit parser normalization, matcher decoding, and specificity scanning for identical handling of escaped identifier boundaries.
- [ ] Add focused colocated DOM matching and cascade regressions for any demonstrated mismatch.
- [ ] Keep all selector tests in root css_test.go; keep implementation in the existing CSS module.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded selector Fuzz; CI failures do not block continued development.

## Dependencies

Stage 199 introduces the reversible marker representation for punctuation that can collide with selector-list, combinator, block, and comment syntax. Stage 200 begins after Stage 199's exact-head verification is recorded, but its audit plan is persisted now so work can continue incrementally.

## Constraints

- Do not broaden supported selector syntax without an explicit requirement.
- Add tests only for demonstrated parser/matcher/specificity mismatches.
- Keep same-module tests colocated in root css_test.go.
- Record CI failures and continue independent development; never mark acceptance before exact-head verification.
