# Stage 1759 — CSS viewport media-query regression expectations

## Findings

The reported `(aspect-ratio >= 1)` failure at 800×600 showed `got true, want false`. The current main-branch regression table already expects true. This is correct: 800 / 600 = 4/3, which satisfies the inclusive lower bound of 1. The evaluator's range comparison is correct; changing production logic would introduce a regression.

The square-viewport orientation cases expected landscape=true and portrait=false. Those expectations conflict with CSS Media Queries: portrait applies when the viewport height is greater than or equal to its width; landscape applies otherwise. The implementation in `page_pipeline.go` already follows that definition.

## Changes

- Corrected the existing square-viewport cases in `page_test.go`:
  - 800×800 is not landscape.
  - 800×800 is portrait.
- Kept all coverage in the existing test file; no new test file was added.
- Confirmed the existing `page_pipeline_test.go` expectation for `(aspect-ratio >= 1)` at 800×600 is already true; no redundant or incorrect change was made to the evaluator.

## Status

**Code/test expectation correction committed directly to `main`.**

Local Go tests were not executable through the GitHub repository editing connection. The user should run:

```powershell
go test . -run '^(TestStylesheetMediaAppliesViewportRangesAndUnits|TestCSSViewportMediaFeatureThresholdBoundaries)$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored, per the project working agreement.

## References

- [CSS Media Queries Level 4 — Orientation](https://www.w3.org/TR/mediaqueries-4/#orientation)
