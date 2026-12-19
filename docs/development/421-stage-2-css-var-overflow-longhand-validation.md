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
- [x] Add `TestCSSVarBackedOverflowLonghandsValidateAfterSubstitution` in root `css_test.go` (`eb17c87`), covering invalid two-component values for each axis, a valid opposite axis, a valid substituted axis, and an invalid important winner.
- [x] Stage 420's computed-value guard also validates expanded axis candidates with `validCSSPropertyValue`; the new tests target both axis-specific paths. No additional implementation change was necessary.
- [ ] Go CI [50422023594](https://github.com/jilieryuyi/go-headless/actions/runs/50422023594) and CSS fuzz [50422023573](https://github.com/jilieryuyi/go-headless/actions/runs/50422023573) are queued for test commit `eb17c87`. Local Go tests/vet have not been run. CI does not block Stage 422.

## Status

IMPLEMENTED; VALIDATION PENDING.
