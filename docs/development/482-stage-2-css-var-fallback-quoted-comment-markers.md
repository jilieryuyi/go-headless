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

- [x] Confirmed regression: `skipCSSComment` ran before quote-state handling, so an unterminated `/*` sequence inside a quoted fallback string could consume the remaining argument and hide the fallback separator.
- [x] Added `TestCSSVarArgumentSplitterIgnoresCommentMarkersInsideQuotedFallbackStrings` in root `css_test.go`, covering unterminated and balanced comment markers plus commas/closing delimiters inside strings.
- [x] Updated `splitCSSVarArguments` to process active quoted-string state before recognizing real comments; actual comments outside strings continue to be skipped.
- [ ] Focused/full tests and vet not independently run in this environment.
- [ ] Go [50431298043](https://github.com/jilieryuyi/go-headless/actions/runs/50431298043) remains queued on exact implementation/test head `ef9ff169fb370a1cf45bc9fb6ced7628aecad336`.
- [x] CSS fuzz [50431297880](https://github.com/jilieryuyi/go-headless/actions/runs/50431297880) passed on that exact head.

## Status

IMPLEMENTED; VALIDATION PENDING.
