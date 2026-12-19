# Stage 548 — Case-sensitive namespace prefixes in functional selector arguments

## Goal
Verify exact-case namespace prefix lookup remains intact when namespace-qualified type and attribute selectors are nested inside functional pseudo-classes.

## Scope
- Exercise case-distinct prefixes inside `:is()` and `:where()` selector lists.
- Exercise case-distinct namespace-qualified attribute selectors inside `:not()`.
- Verify namespace context propagation does not normalize prefix case or accidentally use another prefix binding.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Reviewed existing namespace propagation coverage through `:is()`, `:where()`, and `:not()`.
- [x] Added `:is(SVG|rect)` and `:where(svg|rect)` cases for independent case-distinct prefix bindings.
- [x] Added `:not([SVG|href])` and `:not([svg|href])` cases to verify exact-case attribute lookup.
- [x] No production-code defect demonstrated; namespace context propagation retains exact-case lookup.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-head Go and CSS Fuzz runs; failures or queue delays do not block Stage 549.

## Acceptance
- Nested selectors resolve exact-case namespace prefixes to their declared URI.
- Case-distinct prefixes remain independent inside functional pseudo-classes.
- Existing forgiving/unforgiving selector-list behavior remains unchanged.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI source correction
The appended test initially contained escaped raw-string delimiter characters due to the repository write payload. The delimiter was corrected immediately in a follow-up commit before validation.
