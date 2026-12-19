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

- [ ] Audit lexical ordering in function-boundary scanning.
- [ ] Add direct scanner and runtime regression tests in root `css_test.go`.
- [ ] Fix comment recognition order to ignore comment openers inside strings.
- [ ] Run focused/full tests and vet, or record why execution is unavailable.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
