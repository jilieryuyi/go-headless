# Stage 1810 — Reject malformed media operator boundaries

## Problem

The user re-ran the full test suite and the same three cases still failed after Stage 1808:

- `screen and(min-width: 600px)`
- `screen and/* comment */(min-width: 600px)`
- `((min-width: 600px) or(orientation: landscape))`

The previous fix made the splitter decline to split these operator tokens, but did not mark the input invalid. The remaining text could then flow into another parser path and be accepted as a media type or feature expression.

## Fix

- Change `cssMediaWhitespaceBoundaryAfter` to report a malformed boundary when the first non-comment byte after `and` / `or` is an opening parenthesis.
- Keep ordinary identifier continuations such as `andrew` distinguishable from the operator token; they are not malformed operator boundaries.
- The shared scanner now propagates the malformed-boundary result as invalid input, so media-list, conjunction, and nested-disjunction evaluation fail closed.
- Add direct scanner regression cases for missing whitespace after `and`, comment-adjacent `and`, and missing whitespace after nested `or`.
- All tests remain in the existing `page_pipeline_test.go`.

## Progress

- [x] Reproduce the three reported conditions by tracing the shared scanner and fallback parser path.
- [x] Make malformed operator-plus-parenthesis boundaries invalidate the scan.
- [x] Add scanner-level regression coverage.
- [x] Verify focused and full local tests: the user reported `go test ./... -count=1 -v -timeout 300s` passed after the follow-up fixes.n.
- [x] Commit directly to `main`; CI ignored.

## Verification

**User validation:** `go test ./... -count=1 -v -timeout 300s` — passed (reported 2026-12-23). No CI results were inspected or used.

The user-reported full-suite run failed before this correction. No passing result is claimed for this stage.

```powershell
go test . -run '^(TestCSSViewportMediaCommentsAroundModifiersAndOperators|TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
