# Stage 612 — Replacement-character escapes in functional selectors

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Lock down CSS Syntax replacement-character behavior for NUL and out-of-range hexadecimal escapes when identifiers are matched inside nested functional selectors.

## Changes
- Added `TestCSSFunctionalEscapedIdentifierReplacementRoundTrip` in root `css_test.go`.
- Covered a NUL escape (`\\0 `) and an out-of-range code point (`\\110000`) against a DOM class containing U+FFFD.
- Exercised direct `:has()` matching and nested `:is()` matching.
- Asserted original matching, parse/serialize/parse matching, specificity stability, and computed-style cascade.
- No production-code change was justified; the existing identifier decoder already maps NUL and invalid scalar values to U+FFFD.

## Files
- `css_test.go` — colocated CSS selector regression test.

## Validation
- Test commit: `7ea3ebd81324a93ad8d14074280c2c50f59df873`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- Local Go execution was not available through the GitHub repository interface; do not claim local test success.
- CI remains validation evidence and does not block the next planned increment.

## Handoff
Continue with the next bounded CSS selector/parser regression while Stage 612 CI runs. Revisit this stage's validation markers when exact-head Go and CSS Fuzz results are available.
