# Stage 476 — Align CSS escape consumption across var() token scanners

## Goal

Check whether dependency discovery and runtime substitution recognize the same var() tokens when CSS escapes occur at string and identifier boundaries, especially hexadecimal escapes with optional whitespace terminators.

## Planned changes

- Audit the quote-skipping loops in `cssCustomPropertyReferences`, `containsCSSVarFunction`, and `resolveCSSVariablesWithCycle` against the shared `consumeCSSEscape` implementation.
- Add regression coverage for escaped quotes, hexadecimal escapes, and escaped identifier spellings adjacent to strings/comments.
- Verify that strings containing var()-looking text never add dependency edges or trigger substitution, while actual escaped var() function names remain recognized.
- Keep all tests in root `css_test.go`; change implementation only if tests demonstrate scanner divergence.
- Record focused/full tests and vet availability, plus exact CI status. CI does not block Stage 477.

## Progress

- [ ] Audit escape consumption and quote-state handling across all var() scanners.
- [ ] Add regression tests in root `css_test.go` for escaped quote and hex-escape token boundaries.
- [ ] Add runtime substitution and dependency-graph parity coverage.
- [ ] Fix implementation only if a focused regression demonstrates a mismatch.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
