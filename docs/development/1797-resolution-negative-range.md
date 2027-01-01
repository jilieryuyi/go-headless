# Stage 1797 — Negative-range semantics for resolution media features

Date: 2026-12-23

## Goal

Implement the Media Queries Level 4 negative-range behavior for the `resolution` media feature.

## Implementation

- Negative `<resolution>` bounds are accepted by media-query parsing and retain their sign after conversion from dppx, dpi, or dpcm.
- Zero is rejected as a `<resolution>` value; CSS Values defines the type as strictly positive.
- The renderer's output resolution remains 1dppx. Comparisons against negative bounds therefore evaluate naturally: greater-than comparisons can match, while equality and less-than comparisons do not.
- The change is limited to the existing resolution parser and does not change the renderer's actual output resolution.

## Regression coverage

The existing `page_pipeline_test.go` includes direct, reversed, chained, colon, min/max, stylesheet, and `not` forms, plus zero-value rejection and alternate units.

## Verification

Awaiting user-local focused and full-suite verification.

```powershell
go test . -run '^(TestCSSViewportResolutionNegativeRange|TestStylesheetMediaAppliesForViewport)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Specifications:
- https://www.w3.org/TR/mediaqueries-4/#resolution
- https://www.w3.org/TR/css-values-4/#resolution

All development is performed directly on `main`. CI results are intentionally ignored.
