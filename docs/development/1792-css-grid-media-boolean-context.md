# Stage 1792 — CSS grid media-feature boolean context

## Behavior

The `grid` media feature is discrete and accepts only the `<mq-boolean>` values 0 and 1. This renderer emits bitmap output, so its value is 0: `(grid: 0)` matches, `(grid: 1)` does not, and bare `(grid)` is valid but false in boolean context. `not (grid)` therefore matches.

Discrete media features do not accept `min-` / `max-` prefixes or range comparison syntax; those forms remain invalid rather than being treated as false conditions.

## Changes

- Added valid boolean-context recognition in `cssViewportFeatureCanEvaluate`.
- Added the bitmap baseline to `cssViewportFeatureMatches`.
- Added a focused test to the existing `page_pipeline_test.go`; no new test file.
- Updated `DEVELOPMENT_PLAN.md` and `docs/roadmap.md`; Stage 1791 validation is now marked passed based on the user's full-suite report.

## Verification

Awaiting user-local verification:

```powershell
go test . -run '^TestCSSViewportGridMediaFeature$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Changes are committed directly to `main`. CI results are ignored.

## Reference

- https://www.w3.org/TR/mediaqueries-4/#grid