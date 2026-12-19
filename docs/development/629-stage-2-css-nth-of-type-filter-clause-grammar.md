# Stage 629 — CSS nth-of-type filter-clause grammar boundaries

**Status: PLANNED**

## Goal
Lock down the grammar boundary that permits the optional `of <selector-list>` clause only for `:nth-child()` and `:nth-last-child()`, while ensuring token boundaries and nested/quoted occurrences of the word `of` are handled correctly.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Verify `:nth-of-type()` and `:nth-last-of-type()` reject an `of` clause.
- [ ] Verify valid `:nth-child()` and `:nth-last-child()` filters accept nested functions and quoted `of` text.
- [ ] Verify comments are removed without accidentally creating an `of` token when required whitespace is absent.
- [ ] Cover missing filter selectors and malformed keyword boundaries.
- [ ] Assert parse/serialize/parse behavior and computed-style application for accepted selectors.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 630.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
