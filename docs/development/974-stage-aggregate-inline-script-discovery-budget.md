# Stage 974 — Aggregate inline script discovery budget

## Goal

Bound memory retained by the incremental classic-script discovery primitive across the whole document, not only one script element at a time.

## Implementation

- Track cumulative inline classic-script bytes while scanning; reject input once `maxTotalScriptBytes` would be exceeded.
- Keep the per-script `maxScriptBytes` guard and external-script behavior from Stage 973.
- Configure `x/net/html.Tokenizer` with a buffer limit large enough for one bounded script token plus closing markup. This lets the explicit per-script policy control accepted script size instead of failing early at the tokenizer's smaller default buffer.

## Regression coverage

- `TestScanHTMLScriptTokensEnforcesAggregateInlineScriptLimit` creates multiple individually bounded scripts whose combined source exceeds the aggregate cap.
- Existing per-script and external-script capture regressions remain in `page_pipeline_test.go`.

## Status

Implementation and colocated regression committed. Focused/full tests, race, vet, CGO-disabled checks, and Linux/macOS/Windows CI remain pending.
