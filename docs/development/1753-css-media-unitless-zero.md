# Stage 1753 — Unitless zero in CSS viewport lengths

## Problem

The viewport media-feature length parser accepted only values with explicit units. CSS permits a unitless zero in a length position, so valid conditions such as `(width >= 0)` were rejected.

## Change

- Accept a valid CSS numeric token when its parsed value is exactly zero.
- Keep non-zero unitless numbers invalid; they are not implicitly converted to pixels.
- Preserve existing validation for malformed and non-finite values.

## Regression coverage

Extend `TestStylesheetMediaAppliesViewportRangesAndUnits` in `page_pipeline_test.go` with equality, comparison, and chained-range cases. No new test file.

## Status

Implementation committed directly to `main`; user reported the full local test suite passed after this stage's changes. CI ignored.

## Validation

User-reported result: `go test ./... -count=1 -v -timeout 300s` — all tests passed. No repeat run was performed.


```powershell
go test . -run '^TestStylesheetMediaAppliesViewportRangesAndUnits$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
