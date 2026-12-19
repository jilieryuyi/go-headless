# Stage 607 — Decode escaped attribute-selector modifier identifiers

**Status: PLANNED**

## Objective
CSS attribute-selector modifiers are identifier tokens. Verify and support CSS escapes in the optional `i`/`s` modifier, including namespace-qualified selectors, rather than comparing the raw token spelling.

## Plan
- [ ] Audit the quoted and unquoted attribute-selector suffix parsing paths.
- [ ] Add colocated tests for uppercase literal modifiers and hexadecimal-escaped `i`/`s` modifiers on namespaced attributes.
- [ ] If the escaped-token cases are rejected, decode the modifier with the existing CSS identifier decoder before ASCII case normalization and validation.
- [ ] Assert matching, specificity, and computed style through parse/serialize/parse.
- [ ] Run focused/full tests, vet, and inspect exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 608.

## Constraints
- Work directly on `main`.
- Keep all CSS tests in root `css_test.go`.
- Archive implementation decisions and update the aggregate plan and roadmap.
