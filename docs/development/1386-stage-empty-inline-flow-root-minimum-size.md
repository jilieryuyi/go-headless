# Stage 1386 — retain empty inline flow-root boxes with positive minimum dimensions

## Goal

An otherwise empty atomic inline flow-root must still enter layout when a positive minimum width or height gives it observable geometry. The existing promotion gate already retained boxes with explicit width/height or non-zero padding/border, but incorrectly skipped an empty box whose only geometric constraint was `min-width` or `min-height`.

## Implementation

- Extended `shouldLayoutAtomicInlineBlock` to recognize positive pixel `min-width` and `min-height` values.
- Keep the existing behavior for explicit dimensions and non-zero padding/border.
- Do not promote boxes for zero minimum dimensions; they do not create visible geometry by themselves.
- Percentage minimum dimensions and non-empty intrinsic sizing are not changed in this stage.

## Regression coverage

Added `TestLayoutEmptyInlineFlowRootPositiveMinimumSizeIsLaidOut` to the existing `layout_test.go`:

- Empty inline flow-root with only `min-width: 18px` produces a layout box with 18px content width.
- Empty inline flow-root with only `min-height: 14px` produces a layout box with 14px content height.
- Both cases omit padding and borders to verify the minimum constraint alone causes promotion.
- No new test file.

## Validation

```bash
go test ./... -run '^TestLayoutEmptyInlineFlowRootPositiveMinimumSizeIsLaidOut$' -count=1 -v
go test ./... -run 'TestLayout.*InlineFlowRoot|TestLayout.*InlineBlock' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```

- **Current status:** Implementation and regression committed; local validation pending. No test result is claimed.
- CI results are intentionally ignored per project instruction.
