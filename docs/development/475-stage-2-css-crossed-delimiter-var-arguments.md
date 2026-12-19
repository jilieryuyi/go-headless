# Stage 475 — Keep crossed delimiters from exposing nested var() commas

## Goal

Verify that function-boundary scanning and var() argument splitting apply the same typed simple-block stack rules when closing delimiters are crossed or unmatched. A mismatched closer must not pop a different opening block or expose a comma that is still nested.

## Planned changes

- Audit `findCSSFunctionEnd` and `splitCSSVarArguments` for identical handling of escaped bytes, comments, strings, and typed block nesting.
- Add direct scanner and argument-splitter tests for crossed delimiters such as `([)]`, including commas before and after the matching bracket closer.
- Add an end-to-end fallback substitution case with crossed delimiters in a nested function and a second top-level fallback comma.
- Add a dependency-graph/runtime parity case to ensure a nested var() reference is discovered and resolved consistently when surrounded by crossed delimiter tokens.
- Keep tests in root `css_test.go`; modify implementation only if focused tests demonstrate a mismatch.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 476.

## Progress

- [ ] Audit typed delimiter-stack parity between function-end scanning and var() argument splitting.
- [ ] Add direct scanner, argument splitter, substitution, and dependency-graph parity tests in root `css_test.go`.
- [ ] Fix implementation only if a focused regression demonstrates a mismatch.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
