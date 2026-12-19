# Stage 502 — CSS var() fallback bad-string and comment-boundary recovery

## Goal

Continue CSS custom-property correctness after Stage 501. Inspect exact-head CI evidence, then isolate malformed-string and comment-boundary behavior in `var()` fallback scanning without mixing unrelated shorthand, selector, or layout changes.

## Planned changes

- Inspect the exact-head Stage 501 Go workflow and compare it with the earlier failures.
- Reproduce remaining quoted comment-looking text and CSS bad-string newline recovery cases.
- Keep all CSS tests in root `css_test.go`, beside `css.go`.
- Correct only the shared fallback scanner path, preserving escapes, nested component blocks, comments, and top-level fallback comma detection.
- Run focused tests, full CGO-disabled tests, and vet when execution is available; do not claim unrun checks.
- Record exact-head Go and CSS Fuzz CI. CI is validation evidence, not a development gate; proceed to Stage 503 even if jobs fail or remain queued.

## Progress

- [x] Reviewed the current main head: `bf2fa4cc451096e63ddfc3d353b0ad6f0c5f3ef5`.
- [x] Reviewed Stage 501 implementation commit: `3fd970677bc7903b07df019f1436a60cb180345c`.
- [x] Confirmed Stage 501 separates authored-candidate seeding from variable-backed shorthand expansion and uses `applyCandidate` for cascade arbitration.
- [x] Recorded the Stage 501 pre-fix Go failures and the passing CSS Fuzz run; these results predate the Stage 501 fix and are not validation of the fix.
- [x] Exact-head Go run [50436584075](https://github.com/jilieryuyi/go-headless/actions/runs/50436584075) failed on Ubuntu and Windows; macOS remained queued. The log confirms remaining independent namespace/selector and custom-property/shorthand failures.
- [x] Fixed `findCSSBlockEnd` comment handling order: quote state and escapes now take precedence over comment recognition.
- [x] Added a focused direct scanner regression in root `css_test.go`; existing `TestCSSVarFallbackPreservesUnterminatedCommentLookingString` remains as end-to-end coverage.
- [x] Exact-head Go run [50436707047](https://github.com/jilieryuyi/go-headless/actions/runs/50436707047) failed on Ubuntu/Windows, with macOS queued. The new test initially exposed an off-by-one expectation in the test itself; corrected it in commit `b9b392facb1b63225ae8dd7ddf8b4f0da68c55b9`. Other reported namespace and custom-property failures are independent and remain queued for later stages.
- [x] CSS Fuzz run [50436706997](https://github.com/jilieryuyi/go-headless/actions/runs/50436706997) remained in progress at the last check.
- [ ] Re-run exact-head Go and CSS Fuzz CI for the corrected test commit.

## Status

IMPLEMENTED; VALIDATION PENDING. Proceed to Stage 503 regardless of CI outcome.
