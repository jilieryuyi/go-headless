# Stage 638 — Structural selector matching and functional-pseudo cascade integration

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

## Goal
Exercise the full selector-to-cascade path when structural element selectors are nested inside `:has()`, `:is()`, `:where()`, and `:not()`. Existing tests cover their specificity arithmetic separately; this stage verifies matching, specificity, round-trip stability, and computed styles together.

## Plan
- [x] Added `TestCSSStructuralFunctionalSelectorsMatchAndCascade` in root `css_test.go`.
- [x] Built a sibling list with matching and non-matching descendants and structural positions.
- [x] Covered nested `:has()` under `:where()`, `:is()`, and `:not()`, including direct-child relative selectors.
- [x] Asserted match sets and specificity for each selector.
- [x] Verified serialization round-trip preserves match sets and specificity.
- [x] Verified computed-style cascade distinguishes zero-specificity `:where()` from maximum-branch `:is()` / `:not()`.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 639.

## Implementation
- Test commits: `fa3b4e40d549bd0095a8478ba0f9eaff3058af0b` and `b493eb290e1c95abc074ed2a3ac115e526a3c357` (the latter corrects the test to exercise zero specificity for the entire `:where()` argument).
- No production change was required; this stage adds end-to-end regression coverage for existing matching and cascade behavior.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## Validation update

- The initial Go run for commit `fa3b4e40d549bd0095a8478ba0f9eaff3058af0b` failed because the first `:where()` cascade fixture still had an outer `li` type selector, so its specificity was not zero.
- Corrected the fixture to wrap the entire compound selector in `:where(...)` in commit `b493eb290e1c95abc074ed2a3ac115e526a3c357`.
- Go tests and `go vet` passed on Ubuntu, Windows, and macOS for the corrected commit (workflow run `50459874547`).
- CSS relative-selector fuzz for the corrected commit remained in progress at the last check.
