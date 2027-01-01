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

- [x] Audit `cssCustomPropertyReferences`, `containsCSSVarFunction`, and `resolveCSSVariablesWithCycle`; quote handling consistently skips escaped quote bytes and the shared escape consumer handles hex sequences.
- [x] Add `TestCSSVarScannersIgnoreEscapedQuotesAndHexEscapesInsideStrings`, `TestCSSVarEscapedIdentifierAdjacentToCommentsHasConsistentDependencies`, and `TestCSSVarHexEscapesDoNotExposeStringContentsAsDependencies` in root `css_test.go`.
- [x] Verify runtime substitution, function detection, and dependency discovery agree for escaped strings, hex escapes, comments, and escaped `var` identifiers.
- [x] No implementation change required; the focused test cases show no scanner divergence.
- [x] Test commit `4ef5dcd9997e362f8b7e2622901b68a907f93e12` checked; Go queued [50429706860](https://github.com/jilieryuyi/go-headless/actions/runs/50429706860); CSS has relative-selector fuzz queued [50429706902](https://github.com/jilieryuyi/go-headless/actions/runs/50429706902).

## Status

IMPLEMENTED; VALIDATION PENDING.
