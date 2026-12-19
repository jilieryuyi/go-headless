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
- [ ] Add nested exact-case type and attribute selector cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-head Go and CSS Fuzz runs; failures or queue delays do not block Stage 549.

## Acceptance
- Nested selectors resolve exact-case namespace prefixes to their declared URI.
- Case-distinct prefixes remain independent inside functional pseudo-classes.
- Existing forgiving/unforgiving selector-list behavior remains unchanged.

## Status
PLANNED.
