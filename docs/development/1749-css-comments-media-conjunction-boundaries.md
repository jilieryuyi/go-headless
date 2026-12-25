# Stage 1749 — CSS comments at media conjunction boundaries

## Root cause

The scanner treated CSS comments as skipped source ranges but did not fully preserve CSS tokenization semantics. It cleared real whitespace before comments, checked only the immediate raw byte after `and`, and accepted unterminated comments because the comment skipper returned end-of-input for both closed-at-end and unclosed comments.

## Fix

- Preserve preceding logical whitespace when consuming a comment.
- Check the right side of `and` after skipping comments, then require end-of-input or actual CSS whitespace.
- Verify every skipped comment ends with `*/`; otherwise fail closed.

## Regression coverage

Added cases to the existing `TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries` table for comments after `and`, comments between preceding whitespace and `and`, and unterminated comments.

No new test file.

## Status

Committed directly to `main`; user reported the full local test suite passed. CI ignored.

## Validation

User-reported result: `go test ./... -count=1 -v -timeout 300s` — all tests passed. No repeat run was performed.


```powershell
go test . -run '^TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
