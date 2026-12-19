# Stage 484 — Preserve escaped var identifiers across comment elision

## Goal

Ensure CSS hexadecimal escapes and comments are processed in the correct order when recognizing the `var()` function identifier. The shared scanner must preserve escaped identifier spelling while removing comments, then decode the resulting identifier consistently.

## Planned changes

- Add regression cases for hexadecimal escapes adjacent to comments in `var` identifiers, including `v\\61/**/r(...)` and `v/**/\\61r(...)`.
- Verify function-open recognition, `containsCSSVarFunction`, dependency reference discovery, and runtime substitution all agree.
- Include an escaped custom-property name case to ensure function-name scanning does not interfere with argument-name decoding.
- Preserve invalid escape rejection and ensure a comment is not mistaken for the optional whitespace terminator of a hexadecimal escape.
- Keep implementation in root `css.go` and tests in root `css_test.go`.
- Record focused/full tests, vet, and exact-head CI independently; CI does not block Stage 485.

## Progress

- [ ] Add regression cases for escaped `var` identifiers interleaved with comments.
- [ ] Correct any scanner mismatch demonstrated by the tests.
- [ ] Validate nested fallback/dependency behavior with the same escaped identifier forms.
- [ ] Record focused/full tests and vet where available.
- [ ] Record exact-head Go and CSS fuzz CI results.

## Status

PLANNED.
