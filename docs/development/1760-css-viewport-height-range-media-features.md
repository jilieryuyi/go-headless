# Stage 1760 — CSS viewport height range media features

## Scope

Close a regression-coverage gap in the CSS viewport media-query evaluator. The existing range implementation shares logic for width and height, but the range test table had substantially more width-specific cases.

## Changes

Extended the existing `TestStylesheetMediaAppliesViewportRangesAndUnits` table in `page_pipeline_test.go` with height-specific coverage:

- Feature-first and value-first comparisons.
- Inclusive and exclusive threshold behavior.
- Chained comparisons in both operand orders.
- Absolute and relative CSS length units.
- Negative, non-finite, and malformed bounds.
- Missing viewport-height behavior, which must fail closed.

No production-code change was needed: the shared evaluator already supports height range features. No new test file was created.

## Verification

Run locally:

```powershell
go test . -run '^TestStylesheetMediaAppliesViewportRangesAndUnits$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Local verification is pending user output. CI results are intentionally ignored. All changes are committed directly to `main`.
