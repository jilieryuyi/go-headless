# Stage 451 — CSS var() escaped identifiers and token-boundary safety

## Goal

Extend CSS variable substitution regression coverage for escaped spellings of the `var()` function and custom-property names, while ensuring lookalike identifiers and quoted text are not interpreted as variable functions.

## Planned changes

- Audit `findCSSVarFunctionOpen`, `decodeCSSCustomPropertyName`, and `resolveCSSVariablesWithCycle` for identifier-boundary and escape handling.
- Add focused tests for an escaped `var()` function identifier and an escaped custom-property reference resolving to a normal declaration.
- Add negative cases for a longer identifier ending in `var(` and quoted text containing `var(...)`; these must remain literal custom-property values.
- Keep all CSS tests in root `css_test.go`; change `css.go` only if a focused test exposes a defect.
- Run focused/full tests and `go vet` where execution is available; record exact test-head CI.
- CI failures or pending runs do not block Stage 452.

## Progress

- [x] Audit `findCSSVarFunctionOpen`, `decodeCSSCustomPropertyName`, and `resolveCSSVariablesWithCycle`: function names are decoded case-insensitively, custom-property names are decoded before lookup, and identifier-boundary checks reject `notvar(` as a `var()` token.
- [x] Add `TestCSSVarEscapedIdentifiersAndTokenBoundaries` in root `css_test.go`: escaped function spelling `v\\61r`, escaped custom-property spelling `--t\\6f ne`, lookalike `notvar(...)`, and quoted `var(...)` text.
- [x] No implementation change justified by static audit; regression test targets existing decoding and token-boundary behavior.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; CI is the available validation path.
- [x] Test commit `604a084cba740279f18ddf7e2d4cfd28ad4a21bf` checked; workflow runs: Go queued [50426985646](https://github.com/jilieryuyi/go-headless/actions/runs/50426985646); CSS has relative-selector fuzz queued [50426985722](https://github.com/jilieryuyi/go-headless/actions/runs/50426985722).

## Status

PLANNED.

## Status

IMPLEMENTED; VALIDATION PENDING.
