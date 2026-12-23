# Stage 1751 — Empty entries in CSS media query lists

## Problem

The media-list splitter returns empty strings for leading, trailing, and repeated commas. The evaluator previously interpreted an empty clause as the default media type `all`, causing invalid empty list entries to match.

## Change

Skip empty clauses during evaluation. Keep the existing special case where an entirely empty media attribute means the default applies.

## Regression coverage

Extend existing media-only and viewport media-query tables in `page_pipeline_test.go` for leading, trailing, and repeated commas, including a valid alternative alongside an empty entry. No new test file.

## Status

Implementation committed directly to `main`; user reported the full local test suite passed after this stage's changes. CI ignored.

## Validation

User-reported result: `go test ./... -count=1 -v -timeout 300s` — all tests passed. No repeat run was performed.


```powershell
go test . -run '^(TestStylesheetMediaAppliesHandlesOnlyAndNotModifiers|TestStylesheetMediaAppliesForViewport)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
