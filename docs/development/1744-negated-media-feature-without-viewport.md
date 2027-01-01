# Stage 1744 — Fail closed for negated media features without viewport

## Reported failure

`stylesheetMediaApplies("NOT SCREEN AND (MIN-WIDTH: 700PX)")` incorrectly returned true.

## Root cause

The media-only wrapper delegates with a zero-sized viewport. The width feature therefore evaluated false, but the leading `not` then inverted that unevaluable result to true.

## Fix

- When a media query has feature clauses that are unsupported, malformed, or lack the specific viewport dimensions they require, reject the clause before applying query-level negation.
- Preserve normal whole-query negation when a real viewport is available.
- Add regression cases to the existing media-only and viewport test tables in `page_pipeline_test.go`.
- No new test file.

## Status

Implementation, regression coverage, and plan updates are committed directly to `main`. Local verification is pending. CI is ignored as requested.

## Validation

```powershell
go test . -run '^(TestStylesheetMediaAppliesHandlesOnlyAndNotModifiers|TestStylesheetMediaAppliesForViewport)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
