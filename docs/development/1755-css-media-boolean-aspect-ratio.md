# Stage 1755 — Boolean aspect-ratio media feature

## Problem

The viewport media-query evaluator supported the valued and range forms of `aspect-ratio`, but did not recognize its boolean form, `(aspect-ratio)`.

## Change

- Recognize bare `aspect-ratio` as a boolean range-type media feature.
- Match only when both viewport width and height are available and non-zero.
- Keep unavailable-dimension cases false, including under feature-level `not`.

## Regression coverage

Extend the existing `TestStylesheetMediaAppliesForViewport` table in `page_pipeline_test.go` with positive, case-insensitive, missing-dimension, and negated missing-dimension cases. No new test file.

## Status

Implementation committed directly to `main`; user reported the full local test suite passed after this stage's changes. CI ignored.

## Validation

User-reported result: `go test ./... -count=1 -v -timeout 300s` — all tests passed. No repeat run was performed.


```powershell
go test . -run '^TestStylesheetMediaAppliesForViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
