# Stage 607 — Decode escaped attribute-selector modifier identifiers

**Status: IMPLEMENTED; VALIDATION PENDING**

## Objective
CSS attribute-selector modifiers are identifier tokens. Verify and support CSS escapes in the optional `i`/`s` modifier, including namespace-qualified selectors, rather than comparing the raw token spelling.

## Plan
- [x] Audited both quoted and unquoted attribute-selector suffix parsing paths; both compared raw modifier spellings without decoding CSS escapes.
- [x] Added `TestCSSNamespacedEscapedAttributeSelectorModifiers` in root `css_test.go`, covering uppercase literal `I`, hexadecimal-escaped `i`/`s`, and quoted/unquoted values.
- [x] Fixed both suffix parsing paths to decode modifier identifiers with `decodeCSSIdentifier` before ASCII case normalization and validation (`b1915e8`).
- [x] Asserted matching, specificity, and computed style through parse/serialize/parse.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go/CSS Fuzz CI for fix commit `b1915e8f7e206339759407b305c1eb166cf59762`. The commit-specific workflow query returned no runs at inspection; CI does not block Stage 608.

## Constraints
- Work directly on `main`.
- Keep all CSS tests in root `css_test.go`.
- Archive implementation decisions and update the aggregate plan and roadmap.
