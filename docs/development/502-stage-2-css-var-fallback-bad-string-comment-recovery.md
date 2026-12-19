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
- [ ] Inspect exact-head Go run [50436584075](https://github.com/jilieryuyi/go-headless/actions/runs/50436584075) and CSS Fuzz outcome for the Stage 501 code head.
- [ ] Add focused fallback scanner regressions and implement the narrow correction.
- [ ] Record exact-head verification and next-stage handoff.

## Status

PLANNED; Stage 501 exact-head validation is still pending.
