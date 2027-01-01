# Stage 1754 — Boolean width and height media features

## Problem

The viewport evaluator handled valued and range-form width/height media features, but not boolean context such as `(width)` and `(height)`.

## Change

- Recognize bare `width` and `height` feature names case-insensitively.
- Match when the corresponding viewport dimension is available and non-zero.
- Keep missing dimensions non-matching, including under feature-level `not`, so unavailable data is not accidentally turned into a match.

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
