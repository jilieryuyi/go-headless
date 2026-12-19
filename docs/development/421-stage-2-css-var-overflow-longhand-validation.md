# Stage 421 — CSS variable-backed overflow longhand validation

## Goal

Extend computed-value validation coverage from the `overflow` shorthand to `overflow-x` and `overflow-y`, ensuring a substituted multi-component or unsupported value is discarded without overwriting the initial or independently cascaded axis value.

## Planned changes

- Test multi-component substitution in `overflow-x` and `overflow-y`.
- Test a valid axis value alongside an invalid variable-backed opposite axis.
- Test `!important` invalid axis declarations do not suppress lower-priority valid declarations at computed-value time (the winning invalid declaration remains invalid; do not fall back to lower cascade candidates).
- Keep tests in root `css_test.go`; modify implementation only for reproduced defects.

## Progress

- [x] Stage 420 fixed validation of variable-substituted overflow shorthand values before computed-style assignment.
- [ ] Add focused axis-longhand computed-value regressions.
- [ ] Record Go CI and CSS fuzz independently. CI does not block Stage 422.

## Status

PLANNED.
