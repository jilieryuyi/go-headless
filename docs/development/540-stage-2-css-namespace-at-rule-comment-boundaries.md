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
- [ ] Add comment-aware @namespace prelude regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 541.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
