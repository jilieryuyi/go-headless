# Stage 429 — CSS variable-backed border shorthand zero and token casing

## Goal

Verify border-width token recognition for unitless zero and case-insensitive named width keywords after custom-property substitution, without widening the currently supported length grammar.

## Planned changes

- Cover unitless `0` as a valid border-width component.
- Cover mixed-case `thin`, `medium`, and `thick` tokens.
- Confirm ordinary style/color tokens do not become width candidates.
- Keep tests in root `css_test.go`; only fix demonstrated gaps.
- Track Go CI and CSS fuzz independently. CI does not block Stage 430.

## Progress

- [x] Stage 428 recognizes named width keywords and supported non-negative pixel lengths.
- [x] Add `TestCSSVarBorderShorthandZeroAndCaseInsensitiveNamedWidths` in root `css_test.go` (`db924e1`), covering unitless zero, mixed-case `THiN`, and style/color-only values that must not create width longhands.
- [x] Existing `layoutLengthValue` accepts unitless `0`; `isCSSBorderWidthComponent` uses ASCII case folding for named keywords. No implementation change was needed.
- [ ] Go CI [50422959507](https://github.com/jilieryuyi/go-headless/actions/runs/50422959507) is queued for plan commit; test commit CI run not yet visible in latest run list. CSS fuzz [50422901333](https://github.com/jilieryuyi/go-headless/actions/runs/50422901333) remains in progress for Stage 428 implementation. Local Go tests/vet have not been run. CI does not block Stage 430.

## Status

IMPLEMENTED; VALIDATION PENDING.
