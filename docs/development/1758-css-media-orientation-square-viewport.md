# Stage 1758 — Square-viewport orientation semantics

## Problem

The media-query evaluator classified a square viewport as landscape. CSS Media Queries defines portrait as height greater than or equal to width; landscape applies otherwise.

## Change

- Change portrait matching to `height >= width`.
- Change landscape matching to `width > height`.

## Regression coverage

Add square, portrait, and landscape cases to the existing `TestStylesheetMediaAppliesForViewport` table in `page_pipeline_test.go`. No new test file.

## Status

Implementation committed directly to `main`; a later full-suite run exposed an incorrect expectation in an aspect-ratio range test, not an orientation defect. The expectation was corrected in Stage 1759. Local verification is pending. CI ignored.

## Validation

```powershell
go test . -run '^TestStylesheetMediaAppliesForViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

## References

- [CSS Media Queries Level 4 — Orientation](https://www.w3.org/TR/mediaqueries-4/#orientation)
- [MDN — orientation](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/orientation)
