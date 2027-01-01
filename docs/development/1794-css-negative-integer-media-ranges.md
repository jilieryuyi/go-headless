# Stage 1794 — Negative-range semantics for integer display media features

## Behavior

Media Queries Level 5 defines `color`, `monochrome`, and `color-index` as integer-valued range features that are false in the negative range. Negative bounds are syntactically valid. With the current renderer values (`color: 8`, `monochrome: 0`, `color-index: 0`), comparisons are evaluated numerically: for example, `(color > -1)` matches, `(color < -1)` does not, and `(color: -1)` is valid but does not match. The same signed parsing already used by viewport-segment features is now shared across these integer feature families.

## Changes

- Added a feature-family predicate to select signed integer parsing for `color`, `monochrome`, `color-index`, and viewport segment counts.
- Removed the remaining chain-validation exception that rejected equality operators for viewport-segment range features.
- Expanded existing tests for negative equality, min/max prefixes, simple and reversed comparisons, chained ranges, and feature negation.
- Updated `DEVELOPMENT_PLAN.md` and `docs/roadmap.md`; Stage 1793 is marked validated based on the user's full-suite report.

## Verification

Awaiting user-local verification:

```powershell
go test . -run '^(TestCSSViewportDisplayFeatureRangeNegation|TestCSSViewportSegmentCountMediaFeatures)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Changes committed directly to `main`; CI results ignored.

## Reference

- https://www.w3.org/TR/mediaqueries-5/#media-features