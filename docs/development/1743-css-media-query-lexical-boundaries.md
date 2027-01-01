# Stage 1743 — CSS media-query lexical boundaries

## Scope

Make media-list and conjunction splitting respect CSS lexical constructs instead of interpreting punctuation inside strings, escapes, and comments as query syntax.

## Changes

- Replaced the independent parenthesis-only scanners with shared `splitCSSMediaTopLevel`.
- Track quoted strings, CSS escapes, comments, and nested feature parentheses.
- Reject unmatched parentheses, unterminated strings, and invalid trailing escapes.
- Added direct scanner assertions in `TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries` and integration regressions in the existing `page_pipeline_test.go` media-query table.
- No new test file.

## Status

Production implementation, grouped regression cases, and plan/roadmap updates committed directly to `main`. Local verification is pending. CI is ignored as requested.

## Validation

```powershell
go test . -run '^(TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries|TestStylesheetMediaAppliesHandlesOnlyAndNotModifiers)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
