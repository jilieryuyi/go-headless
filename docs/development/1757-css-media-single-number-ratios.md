# Stage 1757 — Single-number CSS ratios

## Problem

The CSS `<ratio>` grammar allows a single number with an implicit denominator of 1, but the media-query evaluator only accepted slash-separated numerator/denominator values.

## Change

- Accept `1` as the ratio `1/1`.
- Reuse the shared ratio parser for valued aspect-ratio features and range comparisons.
- Permit a zero numerator as a degenerate ratio; continue rejecting zero denominators and non-finite values.

## Regression coverage

Extend the existing viewport media-query tests in `page_pipeline_test.go`. No new test file.

## Status

Implementation committed directly to `main`; user reported `go test ./... -count=1 -v -timeout 300s` passed after Stage 1757 changes. CI ignored.

## Validation

User-reported result: `go test ./... -count=1 -v -timeout 300s` — all tests passed. No repeat run was performed.


```powershell
go test . -run '^(TestStylesheetMediaAppliesForViewport|TestStylesheetMediaAppliesViewportRangesAndUnits)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

## Reference

- [CSS Values and Units Level 4 — Ratios](https://www.w3.org/TR/css-values-4/#ratios)

## Follow-up correction

A later full-suite run exposed an incorrect expected value for `(aspect-ratio >= 1)` at an 800×600 viewport. The correct result is true because 800/600 = 1.333…. The test expectation was corrected in Stage 1759; the production evaluator was not changed.
