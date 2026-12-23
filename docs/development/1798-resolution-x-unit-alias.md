# Stage 1798 — CSS resolution `x` unit alias

Date: 2026-12-23

## Goal

Support the CSS Values and Units Level 4 `x` alias for the `dppx` resolution unit.

## Implementation

- Parse `x` with the same conversion factor as `dppx`.
- Unit matching remains ASCII case-insensitive.
- Preserve the existing strictly-positive `<resolution>` value rule and Media Queries negative-range behavior.
- No change to the renderer's effective output resolution (1dppx).

## Regression coverage

The existing `page_pipeline_test.go` covers `x` in equality, comparisons, `min-resolution`, `max-resolution`, uppercase spelling, negative bounds, and zero rejection.

## Verification

Awaiting user-local focused and full-suite verification.

```powershell
go test . -run '^(TestCSSViewportResolutionNegativeRange|TestStylesheetMediaAppliesForViewport)$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Specification: https://www.w3.org/TR/css-values-4/#resolution

All development is performed directly on `main`. CI results are intentionally ignored.
