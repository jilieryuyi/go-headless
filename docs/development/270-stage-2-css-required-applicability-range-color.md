# Stage 270 — Required attribute applicability for range/color inputs

## Goal

Correct static `:required` / `:optional` matching and constraint validity for input types that do not support the HTML `required` attribute.

## Plan and progress

- [x] Audit `isCSSRequiredAttributeApplicable`; `range` and `color` currently fall through as applicable.
- [ ] Exclude range and color from required/optional pseudo-class applicability.
- [ ] Ensure required attributes on those types do not invalidate them.
- [ ] Add colocated tests in `css_validity_container_test.go` while preserving number/checkbox/radio behavior.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.
