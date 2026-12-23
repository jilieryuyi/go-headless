# Stage 1759 — Correct single-number aspect-ratio range expectation

## Reported failure

The full test suite reported:

```
stylesheetMediaAppliesForViewport("(aspect-ratio >= 1)", 800, 600) = true, want false
```

## Diagnosis

This was an incorrect test expectation, not a production-code defect. The viewport ratio is 800/600 = 1.333…, which is greater than 1. CSS permits a single number as a ratio value, so `1` means 1/1.

## Fix

Changed the expected result for this case from false to true in the existing `TestStylesheetMediaAppliesViewportRangesAndUnits` table. No production code change and no new test file.

## References

- [MDN: CSS `<ratio>` data type](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Values/ratio)
- [W3C: Media Queries Level 4 — aspect-ratio](https://www.w3.org/TR/mediaqueries-4/#aspect-ratio)

## Status

Test expectation fix committed directly to `main`; waiting for user-local verification. CI ignored.

## Validation

```powershell
go test . -run '^TestStylesheetMediaAppliesViewportRangesAndUnits$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
