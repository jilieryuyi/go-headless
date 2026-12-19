# Stage 540 — Comment boundaries in CSS @namespace prelude declarations

## Goal
Verify comments in @namespace at-rule preludes preserve at-keyword, namespace-prefix, URL-function, and quoted-URI token boundaries.

## Scope
- Cover comments between namespace prefixes and quoted URI or url() values.
- Verify comment-like text inside quoted namespace URIs remains literal.
- Verify comments do not synthesize required separation between the @namespace at-keyword and its prefix.
- Exercise namespace binding application through subsequent qualified attribute selectors.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected parseCSS prelude handling, stripCSSComments, and existing @namespace URI/prefix token tests.
- [x] Added cases for comments between the namespace prefix and quoted URI or `url()` function.
- [x] Verified comment-like bytes inside quoted namespace URIs remain literal.
- [x] Verified a comment does not synthesize required whitespace between the `@namespace` keyword and its prefix.
- [x] Preserved the actual whitespace boundary before `url()` where the prefix and function name would otherwise merge into one identifier.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 541.

## Status
IMPLEMENTED; VALIDATION PENDING.
