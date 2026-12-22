# Stage 1392 — percentage min-width for empty inline flow-root boxes

## Goal

Retain an otherwise empty atomic inline flow-root when a positive percentage `min-width` resolves to a non-zero used width. Pixel minimum dimensions were already handled, but the promotion gate did not recognize percentage minimum widths even though the shared width resolver supports them.

## Implementation

- Extend `shouldLayoutAtomicInlineBlock` to recognize a positive percentage `min-width`.
- Leave used-value calculation to `resolveBlockWidth`, which resolves percentage width constraints against the available containing-block inline size.
- Do not change percentage `min-height`: it depends on a definite containing-block height and will be handled separately.

## Regression coverage

Added `TestLayoutEmptyInlineFlowRootPercentageMinimumWidthIsLaidOut` to the existing `layout_test.go`:

- Parent establishes a flow-root with a 240px content width.
- Empty atomic inline flow-root has `width: auto; min-width: 25%` and no padding/border.
- Expected used content width is 60px.
- No new test file.

## Validation

```bash
go test ./... -run '^TestLayoutEmptyInlineFlowRootPercentageMinimumWidthIsLaidOut$' -count=1 -v
go test ./... -run 'TestLayout.*InlineFlowRoot|TestLayout.*InlineBlock' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```

- **Current status:** Implementation and regression committed; local validation pending. No test result is claimed.
- CI results are intentionally ignored per project instruction.
