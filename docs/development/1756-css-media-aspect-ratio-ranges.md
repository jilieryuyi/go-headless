# Stage 1756 — Aspect-ratio range media features

## Problem

Viewport range parsing handled width and height comparisons but did not support Media Queries Level 4 range syntax for the `aspect-ratio` feature.

## Change

- Compare the computed viewport ratio with a ratio bound.
- Support feature-first and value-first comparisons, plus chained ranges.
- Validate both ratio components as finite positive CSS numbers and reject malformed or zero-denominator values.
- Require both viewport dimensions to be available.

## Regression coverage

Add positive, boundary, reversed, chained, malformed-ratio, and missing-dimension cases to the existing `TestStylesheetMediaAppliesViewportRangesAndUnits` table in `page_pipeline_test.go`. No new test file.

## Status

Implementation committed directly to `main`; user reported `go test ./... -count=1 -v -timeout 300s` passed after Stage 1756 changes. CI ignored.

## Validation

User-reported result: `go test ./... -count=1 -v -timeout 300s` — all tests passed. No repeat run was performed.


```powershell
go test . -run '^TestStylesheetMediaAppliesViewportRangesAndUnits$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
