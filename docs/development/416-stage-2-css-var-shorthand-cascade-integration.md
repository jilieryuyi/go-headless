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
- [ ] Add computed-style cascade regressions for invalid and valid substituted shorthand values.
- [ ] Fix any demonstrated defect; record Go CI and CSS fuzz independently. CI does not block Stage 417.

## Status

PLANNED.
