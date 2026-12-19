# Stage 422 — CSS overflow var() fallback computed-value boundaries

## Goal

Verify that fallback arguments substituted into `overflow`, `overflow-x`, and `overflow-y` are validated as final property values, including nested fallbacks and invalid fallback component counts.

## Planned changes

- Test a missing custom property with a valid two-axis overflow fallback.
- Test a missing custom property with an invalid three-component overflow fallback.
- Test nested fallback resolution feeding one axis and the shorthand.
- Confirm invalid winning fallback declarations do not reveal lower-priority cascade candidates.
- Keep tests in root `css_test.go`; modify implementation only for reproduced defects.

## Progress

- [x] Stage 420 fixed post-substitution validation for overflow shorthand.
- [x] Stage 421 added overflow axis-longhand validation coverage.
- [x] Add `TestCSSVarOverflowFallbacksValidateAfterNestedSubstitution` in root `css_test.go` (`69b6d82`), covering valid two-axis fallback, nested fallback, invalid three-component fallback for both axes, and an invalid important winner.
- [x] Stage 420's post-substitution `validCSSPropertyValue` guard handles these fallback results; source audit found no further implementation gap, so no additional code change was needed.
- [ ] Go CI [50422092664](https://github.com/jilieryuyi/go-headless/actions/runs/50422092664) and CSS fuzz [50422092648](https://github.com/jilieryuyi/go-headless/actions/runs/50422092648) are queued for test commit `69b6d82`. Local Go tests/vet have not been run. CI does not block Stage 423.

## Status

IMPLEMENTED; VALIDATION PENDING.
