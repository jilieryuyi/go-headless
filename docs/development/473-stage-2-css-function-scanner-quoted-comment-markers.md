# Stage 473 — Preserve quoted strings before recognizing comments in function scans

## Goal

Ensure function-boundary scanning applies CSS lexical precedence correctly: comment openers are recognized only outside quoted strings. The Stage 471 comment-skip step must not reinterpret literal `/*` text inside a string as a real comment.

## Planned changes

- Audit the ordering of quote-state handling, escapes, and `skipCSSComment` in `findCSSFunctionEnd`.
- Add direct scanner tests for unterminated comment-looking text inside strings, delimiter characters inside quoted strings, and escaped quote handling.
- Add a var() fallback integration test whose quoted string contains `/*` without a matching `*/`; the function must still close normally.
- Move comment skipping after active quote-state handling, preserving escape processing and actual comment skipping outside strings.
- Keep tests in root `css_test.go`.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 474.

## Progress

- [x] Audit `findCSSFunctionEnd`: Stage 471 initially skipped comments before checking active quote state, incorrectly treating literal `/*` inside strings as a real comment.
- [x] Add `TestCSSFunctionEndPreservesCommentMarkersInsideStrings` and `TestCSSVarFallbackPreservesUnterminatedCommentLookingString` in root `css_test.go`.
- [x] Move comment skipping after escape and active-quote handling so only actual comments outside strings are skipped.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `067d4c4118bec0b54c0e697194a191a0f8f26b60` checked; workflow runs: Go queued [50429261165](https://github.com/jilieryuyi/go-headless/actions/runs/50429261165); CSS has relative-selector fuzz queued [50429261154](https://github.com/jilieryuyi/go-headless/actions/runs/50429261154).

## Status

IMPLEMENTED; VALIDATION PENDING.
