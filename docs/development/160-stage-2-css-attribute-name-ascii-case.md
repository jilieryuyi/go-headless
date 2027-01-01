# Stage 160 — CSS attribute-name ASCII case matching

## Goal

Audit HTML attribute-name matching for the CSS attribute selector implementation. HTML attribute names are ASCII case-insensitive; non-ASCII code points must not be folded into ASCII letters through Unicode-wide case equivalence.

## Plan

1. Add direct matcher regressions for ASCII case variants and Unicode lookalikes (including Kelvin sign versus ASCII K).
2. Reproduce the behavior against manually constructed DOM nodes so parser normalization cannot hide the matcher contract.
3. If reproduced, replace Unicode-wide name folding with ASCII-only case folding and retain case-sensitive attribute values unless the selector has the `i` flag.
4. Keep all CSS tests in root `css_test.go`; validate and record CI independently without blocking later stages.

## Progress

- [x] Inspected `parseCSSAttributeSelector` and `matchesCSSAttributeSelector`; attribute names currently use `strings.EqualFold`, which applies Unicode case folding.
- [x] Add direct matcher regressions for ASCII case variants and Kelvin-sign/ASCII-K separation in root `css_test.go` (test commit `dd7d3a6e024a1b7c01b60128cf208f043b510ff4`).
- [x] Reproduced the Unicode-fold mismatch and changed attribute-name comparison from `strings.EqualFold` to existing ASCII-only `asciiLower` (production commit `74fbcd0af99b8402a66403814396302e96ec26e1`).
- [x] Ubuntu and Windows Go tests/vet passed on exact production head in run `50255370166`.
- [ ] macOS Go tests/vet remains queued in run `50255370166`.
- [x] Bounded CSS Fuzz passed on exact production head in run `50255370124`. CI does not block Stage 161.

## Test organization

Keep all CSS tests in the existing root `css_test.go`.
