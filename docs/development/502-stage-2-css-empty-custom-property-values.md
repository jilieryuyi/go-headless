# Stage 502 — Preserve empty custom properties and CSS string/comment boundaries

## Goal

Correct two closely related CSS custom-property pipeline defects surfaced by Stage 501 CI: preserve present-empty custom properties and prevent comment-like text inside quoted strings from truncating stylesheet blocks.

## Planned changes

- Preserve empty custom-property values while continuing to reject empty ordinary declarations.
- Treat empty ordinary-property `var()` substitutions as invalid at computed-value time.
- Ensure stylesheet block scanning honors quote state before comment recognition.
- Keep all CSS regressions in root `css_test.go` beside `css.go`.
- Record exact-head Go and CSS Fuzz CI; CI failures do not block Stage 503.

## Progress

- [x] Stage 501 Go [50436770602](https://github.com/jilieryuyi/go-headless/actions/runs/50436770602) isolated present-empty custom-property failures after the shorthand cascade correction.
- [x] Preserved empty/whitespace-only custom-property declarations in `parseCSSDeclarationsWithoutCommentRemoval`, while rejecting empty ordinary declarations.
- [x] Made empty ordinary-property `var()` substitutions invalid at computed-value time, preserving modeled initial/inherited values.
- [x] Added `TestParseCSSDeclarationsPreservesEmptyCustomProperties` in root `css_test.go`; existing end-to-end empty-fallback and shorthand tests remain colocated.
- [x] Fixed `findCSSBlockEnd` so quoted comment-like text is not treated as a comment.
- [x] Added `TestCSSBlockEndPreservesCommentMarkersInsideStrings` in root `css_test.go`.
- [x] Stage 502 Go [50436707047](https://github.com/jilieryuyi/go-headless/actions/runs/50436707047) failed on Ubuntu/Windows; macOS remained queued. The run used the pre-correction scanner assertion, whose off-by-one expectation was corrected in commit `b9b392facb1b63225ae8dd7ddf8b4f0da68c55b9`. Other reported failures include namespace, overflow, escaped-token, and malformed-var regressions.
- [x] CSS Fuzz [50436706997](https://github.com/jilieryuyi/go-headless/actions/runs/50436706997) passed.
- [ ] Focused/full tests and vet not run locally in this environment.
- [ ] Exact-head Go/CSS Fuzz validation for the combined Stage 502 code/test head is pending; no later exact-head Go run is available.

## Status

IMPLEMENTED; VALIDATION PENDING. Proceed to Stage 503 regardless of CI outcome.
