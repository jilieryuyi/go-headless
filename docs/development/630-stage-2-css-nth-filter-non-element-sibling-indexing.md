# Stage 630 — Filtered nth-child indexing with non-element siblings

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

## Goal
Verify that filtered structural sibling indexing counts only element siblings that match the `of` selector list, ignoring comments and text nodes in both forward and reverse directions.

## Plan
- [x] Added `TestCSSNthOfFiltersIgnoreNonElementSiblings` in root `css_test.go`.
- [x] Built mixed text/comment/element sibling fixtures with eligible and ineligible elements.
- [x] Covered `:nth-child(... of ...)` and `:nth-last-child(... of ...)` with nested `:is()` / `:where()` filters.
- [x] Asserted non-matching elements and non-element nodes do not affect filtered positions.
- [x] Verified selector round-trip, specificity, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 631.

## Implementation
- Test commits: `ee0bbf0eeb1c2de82a1a89322738c12b4b8f90d0` and `9ad8d5ac3648b3de33a33d9a09547852815e940d` (assertion-loop correction).
- No production change was required; existing structural matching skips non-element siblings.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## Validation update

- Go test and `go vet` passed on Ubuntu, Windows, and macOS in cumulative commit `52b3842b1a58f7f0b56df3103ded3171b196b249`; this commit includes this stage's tests and subsequent CSS test additions through Stage 634.
- CSS relative-selector fuzz workflow for that commit was still running at the last status check; no pass is claimed yet.
