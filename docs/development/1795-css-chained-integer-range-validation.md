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


## Follow-up: correcting test expectations from the latest full-suite report

The report exposed incorrect expectations in the regression tests rather than a new runtime defect:

- `(horizontal-viewport-segments = 1 = 2)` places the feature at the start of a five-token expression. Media Queries Level 4 range grammar requires the feature to be the middle operand for a chained comparison, so this is invalid and does not match.
- `(0 = horizontal-viewport-segments = 2)` is valid syntax, but both equality comparisons are false for the renderer's actual value of 1; its match expectation is false.
- `(color > -1)` is true. The spec explicitly says negative bounds are valid; comparisons using greater-than against a negative bound evaluate according to the numeric relationship. This case must not be expected false.

The tests were corrected in the existing `page_pipeline_test.go`. No runtime code change was needed for these three expectations. Stage remains pending user-local verification.

Reference: https://www.w3.org/TR/mediaqueries-4/#mq-range-context
