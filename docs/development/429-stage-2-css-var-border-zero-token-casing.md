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
- [ ] Add focused zero/casing and non-width-token regressions.
- [ ] Record CI status; local tests/vet status must be explicit.

## Status

PLANNED.
