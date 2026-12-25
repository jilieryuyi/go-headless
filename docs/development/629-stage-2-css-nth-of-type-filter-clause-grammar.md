# Stage 629 — CSS nth-of-type filter-clause grammar boundaries

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

## Goal
Lock down the grammar boundary that permits the optional `of <selector-list>` clause only for `:nth-child()` and `:nth-last-child()`, while ensuring token boundaries and nested/quoted occurrences of the word `of` are handled correctly.

## Plan
- [x] Added colocated regression tests in root `css_test.go`.
- [x] Verified `:nth-of-type()` and `:nth-last-of-type()` reject an `of` clause while accepting ordinary An+B arguments.
- [x] Verified valid `:nth-child()` and `:nth-last-child()` filters accept nested functions and quoted `of` text.
- [x] Verified comments are removed without accidentally creating an `of` token when required whitespace is absent.
- [x] Covered missing filter selectors and malformed keyword boundaries.
- [x] Asserted parse/serialize/parse behavior and computed-style application for accepted selectors.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 630.

## Implementation
- Test commit: `4db387c5115a4fc2051a44c3d25b023a58bf8ba3`.
- No production change was required; existing parser guards enforce the filter-clause restriction.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## Validation update

- Go test and `go vet` passed on Ubuntu, Windows, and macOS in cumulative commit `52b3842b1a58f7f0b56df3103ded3171b196b249`; this commit includes this stage's tests and subsequent CSS test additions through Stage 634.
- CSS relative-selector fuzz workflow for that commit was still running at the last status check; no pass is claimed yet.
