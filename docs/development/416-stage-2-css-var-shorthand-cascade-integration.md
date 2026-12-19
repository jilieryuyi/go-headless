# Stage 416 — CSS variable substitution and shorthand cascade integration

## Goal

Verify that substituted component values are validated and expanded as shorthands only at computed-value time, without allowing invalid substitutions to overwrite valid longhands or acquire CSS-wide keyword behavior.

## Planned changes

- Test a var()-backed shorthand whose substitution is an invalid component sequence.
- Test that invalid-at-computed-value shorthand does not clobber independently cascaded longhands.
- Test that a valid substituted shorthand expands and competes by original importance/source order.
- Test a custom property that substitutes a CSS-wide keyword into a shorthand or longhand.
- Keep tests in root `css_test.go`; fix only proven cascade defects.

## Progress

- [x] Audited current deferred shorthand expansion and candidate application in computed-style construction.
- [x] Add `TestCSSVarBackedShorthandExpansionRespectsValidityAndCascadeOrder` in root `css_test.go` (`a93f668`) covering invalid five-component substitution, later valid shorthand precedence, and later longhand precedence.
- [x] Audited the existing deferred expansion/candidate application path; no implementation defect established by source inspection, so no speculative `css.go` change was made.
- [ ] Go CI [50421501713](https://github.com/jilieryuyi/go-headless/actions/runs/50421501713) and CSS fuzz [50421501634](https://github.com/jilieryuyi/go-headless/actions/runs/50421501634) are queued for test commit `a93f668`. Local Go tests/vet have not been run. CI does not block Stage 417.

## Status

IMPLEMENTED; VALIDATION PENDING.
