# Stage 1795 — Explicit chained integer media-range validation

## Reported failure

The full test run reported that `cssViewportFeatureCanEvaluate` rejected valid chained integer range syntax for viewport-segment features, including mixed equality and ordering operators.

## Fix

- Added `cssViewportIntegerRangeCanEvaluate`, which validates the middle feature name, both comparison operators, and both integer bounds independently of the feature's current value.
- Routed chained integer display-feature syntax through this validator.
- Added regression coverage for the four reported expressions, including an equality chain that is syntactically valid but does not match the renderer's one-segment value.
- Kept tests in the existing `page_pipeline_test.go`.

## Verification

Awaiting user-local verification:

```powershell
go test . -run '^TestCSSViewportSegmentCountMediaFeatures$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Direct `main`; CI results ignored.

## References

- https://www.w3.org/TR/mediaqueries-4/#mq-range-context
- https://www.w3.org/TR/mediaqueries-5/#horizontal-viewport-segments
