# Stage 629 — CSS nth-of-type filter-clause grammar boundaries

**Status: IMPLEMENTED; VALIDATION PENDING**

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
