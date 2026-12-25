# Stage 628 — Reject malformed CSS An+B formulas

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Add direct grammar regression coverage for malformed An+B expressions so invalid coefficients, signs, whitespace placement, and incomplete `of` clauses are rejected consistently.

## Plan
- [x] Added colocated parser tests in root `css_test.go`.
- [x] Covered missing offsets and repeated/misplaced signs.
- [x] Covered whitespace in forbidden positions within the An+B formula.
- [x] Covered incomplete `of` selector clauses.
- [x] Included valid neighboring cases, comment removal, and valid `of` clauses.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 629.

## Implementation
- Test commit: `1de399d53984daae913bee208c97b8fb62ebd9f5`.
- Added direct tests for `normalizeCSSNthArgument`; no production change was needed.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
