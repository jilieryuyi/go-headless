# Stage 411 — CSS empty var() substitution in shorthand consumers

## Goal

Verify that an empty custom-property substitution remains an invalid-at-computed-value result for shorthand declarations and does not accidentally expand to initial shorthand components or activate a fallback that should not apply.

## Planned changes

- Cover a present empty custom property consumed by a shorthand with a non-empty fallback.
- Cover an absent custom property with an explicitly empty fallback in a shorthand.
- Verify invalid shorthand declarations preserve the modeled initial values and do not overwrite competing longhand declarations.
- Keep tests in root css_test.go; modify css.go only if a regression demonstrates an implementation defect.

## Progress

- [x] Stage 410 added resolver and longhand computed-style coverage for explicit empty fallback and present-empty custom-property values (49e39b7).
- [x] Audited deferred shorthand expansion: it occurs after substitution and skips empty/invalid resolved values; add direct integration coverage for this boundary.
- [x] Add `TestCSSVarEmptySubstitutionDoesNotExpandShorthandsOrOverrideLonghands` in root `css_test.go` (`a46c5d9`) covering present-empty and explicit-empty-fallback substitutions in margin/padding plus longhand winner preservation.
- [x] Existing deferred shorthand expansion skips empty resolved values as expected by inspection; no `css.go` change was justified.
- [ ] Go CI [50420750857](https://github.com/jilieryuyi/go-headless/actions/runs/50420750857) and CSS fuzz [50420750907](https://github.com/jilieryuyi/go-headless/actions/runs/50420750907) are queued for `a46c5d9`. Local Go tests/vet have not been run in this environment. CI does not block Stage 412.

## Status

IMPLEMENTED; VALIDATION PENDING.
