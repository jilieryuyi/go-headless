# Stage 170 — Escaped CSS function names in var() scanning

## Goal

Recognize valid CSS-escaped spellings of the `var()` function, such as `v\\61r(` and `\\76 ar(`, while preserving function-token boundaries, strings, and escaped-identifier behavior.

## Audit findings

- Both variable substitution and dependency scanning currently match the literal four-byte sequence `var(` (ASCII case-insensitive).
- CSS identifiers can contain escapes, so escaped function names decode to the same identifier but are currently skipped or misclassified.
- The existing `decodeCSSIdentifier` and `consumeCSSEscape` helpers already provide the required escape decoding and token boundaries.

## Plan

1. Add regressions for hexadecimal escaped function names, optional hex-escape terminators, mixed ASCII case, string literals, and escaped-prefix boundaries.
2. Add a shared scanner that consumes a CSS identifier (including escapes), requires an immediately following `(`, decodes the identifier, and matches ASCII-insensitive `var`.
3. Use the scanner in both substitution and dependency scanning; skip complete CSS escapes when a candidate is not a `var()` function.
4. Keep tests in root `css_test.go`; validate exact production head with tests/vet and bounded CSS Fuzz. CI is non-blocking.

## Progress

- [x] Confirmed both `var()` scanners only recognize literal `var(` and do not decode escaped function names.
- [x] Added hexadecimal escape, optional terminator, mixed-case, quoted-string, and escaped-prefix regressions in root `css_test.go` (test commit `b7784e2c`).
- [x] Added `findCSSVarFunctionOpen` to decode CSS function identifiers and use it in both substitution and dependency scanning; non-matching escapes are consumed as complete CSS escapes (production commits `ea0fd556`, `09baba73`).
- [x] Ubuntu and Windows Go tests/vet passed on production head `09baba73` in run `50258817534`.
- [x] Bounded CSS Fuzz passed on the same production head in run `50258817592`.
- [ ] macOS remains queued in `50258817534`.
- [x] An earlier Fuzz attempt caught an invalid multi-character rune literal in the first scanner draft; corrected it in `09baba73`.
- [ ] macOS remains queued in `50258817534`.
