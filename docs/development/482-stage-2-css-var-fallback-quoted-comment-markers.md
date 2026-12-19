# Stage 482 — Preserve comment markers inside quoted var() fallback strings

## Goal
Ensure `splitCSSVarArguments` treats comment-looking sequences inside quoted strings as string contents, not CSS comments. The current scan checks `skipCSSComment` before its quote state, which can delete literal `/* ... */` text from fallback payloads and can skip delimiters within those strings.

## Planned changes

- Add direct scanner tests and end-to-end custom-property tests for quoted `/* ... */` and `*/` sequences in `var()` fallback strings.
- Include commas and closing delimiters inside the quoted text to verify they do not split or close the outer `var()` function.
- Move comment recognition behind the active quote-state handling in `splitCSSVarArguments`, preserving escaped quote/newline behavior.
- Keep implementation in root `css.go` and tests in root `css_test.go`.
- Record exact-head Go and CSS fuzz CI independently; CI does not block Stage 483.

## Progress

- [ ] Confirm regression in current `splitCSSVarArguments` behavior.
- [ ] Add scanner and end-to-end fallback string coverage.
- [ ] Fix quote/comment handling with minimal scope.
- [ ] Run focused/full tests and vet where available; record limitations separately from CI.
- [ ] Record exact-head Go and CSS fuzz CI results.

## Status

PLANNED.
