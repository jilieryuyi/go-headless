# Stage 1793 — Signed integers and equality ranges for viewport-segment media features

## Behavior

`horizontal-viewport-segments` and `vertical-viewport-segments` are integer-valued range media features. Their syntax accepts signed integer bounds. The current headless viewport has one segment on each axis, so negative equality bounds are valid but do not match; negation can therefore match them. Signed parsing is deliberately limited to these segment features so existing color-depth integer handling is unchanged.

## Changes

- Added `cssViewportMediaInteger` to select signed parsing only for viewport-segment features.
- Reused it for colon equality, `min-` / `max-` comparisons, MQ4 simple ranges, and chained ranges.
- Removed the incorrect restriction on `=` operators: viewport-segment features are range features and support equality in simple and chained comparison syntax.
- Expanded the existing `TestCSSViewportSegmentCountMediaFeatures` table with signed bounds, overflow, equality/reversed/chained range and negation cases.
- Updated the plan and roadmap; Stage 1792 full-suite verification is recorded from the user's report.

## Verification

Awaiting user-local verification:

```powershell
go test . -run '^TestCSSViewportSegmentCountMediaFeatures$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Changes committed directly to `main`; CI results ignored.

## Reference

- https://www.w3.org/TR/mediaqueries-5/#horizontal-viewport-segments