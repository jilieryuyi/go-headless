# Stage 1875 — Reversed negative viewport comparison regression matrix

## Scope

Extend the CSS viewport media-feature regression coverage immediately after the reversed-negative-range matcher fix.

## Changes

- Added `TestCSSViewportReversedNegativeRangeComparisons` to the existing `page_pipeline_test.go`.
- Covers all four comparison operators for negative-left-bound comparisons against both `width` and `height`.
- Covers zero-width and zero-height viewports.
- No production code changed and no new test file created.

## Status

- Regression test implementation: complete.
- Focused local validation: pending user execution.
- Full local validation: pending user execution.
- CI: intentionally ignored.

## Commands

```powershell
git pull origin main
go test . -run '^(TestCSSViewportReversedNegativeRangeComparisons|TestStylesheetMediaAppliesForViewport)$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
