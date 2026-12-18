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

## Progress update

- [x] Excluded `range` and `color` from `isCSSRequiredAttributeApplicable`.
- [x] Guarded static missing-value checks with required-attribute applicability so these attributes no longer invalidate those controls.
- [x] Added colocated regressions comparing range/color with number, checkbox, and radio controls in `css_validity_container_test.go`.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [f2848892a530a59b708cb2b79d324b40ef92d993](https://github.com/jilieryuyi/go-headless/commit/f2848892a530a59b708cb2b79d324b40ef92d993).
Test commit: [c58b3cbb5210f23e18386de766e3f645504341b8](https://github.com/jilieryuyi/go-headless/commit/c58b3cbb5210f23e18386de766e3f645504341b8).
