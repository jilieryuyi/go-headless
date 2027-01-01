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

- [x] Added regression cases for `v\\61/**/r(...)`, `v/**/\\61r(...)`, an escaped custom-property name, and a hexadecimal escape with its whitespace terminator.
- [x] Verified function-open recognition, `containsCSSVarFunction`, dependency references, and runtime substitution across the escaped forms.
- [x] Added rejection coverage for an escaped newline in a function identifier.
- [x] Existing shared scanner preserves the raw CSS escape spelling while eliding comments, then decodes the assembled identifier; no implementation change was needed after the cross-path tests.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Exact implementation/test head `cfb752e553c3a09171dd30197a59c75db34aa12b`: Go [50431825961](https://github.com/jilieryuyi/go-headless/actions/runs/50431825961) queued; CSS fuzz [50431825971](https://github.com/jilieryuyi/go-headless/actions/runs/50431825971) in progress.

## Status

IMPLEMENTED; VALIDATION PENDING.
