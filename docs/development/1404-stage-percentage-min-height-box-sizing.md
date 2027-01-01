# Stage 1404 — percentage min-height box-sizing regression coverage

## Goal

Verify that an empty atomic inline flow-root box promoted by a positive percentage `min-height` keeps the existing content-box and border-box sizing semantics.

## Regression

Added `TestLayoutEmptyInlineFlowRootPercentageMinimumHeightBoxSizing` to the existing `layout_test.go`:

- Containing block: definite `height: 200px`.
- Atomic inline flow-root: `min-height: 25%`, with 14px total vertical padding and border edges.
- `content-box`: 50px content height and 64px outer height.
- `border-box`: 36px content height and 50px outer height.

The test exercises the existing `constrainBlockContentHeight` edge conversion; no new production sizing path or test file is needed.

## Validation

```bash
go test ./... -run '^TestLayoutEmptyInlineFlowRootPercentageMinimumHeight(BoxSizing|RequiresDefiniteContainingHeight)$' -count=1 -v
go test ./... -run 'TestLayout.*InlineFlowRoot|TestLayout.*InlineBlock' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```

- **Current status:** Regression committed; local validation pending. No test result is claimed.
- CI results are intentionally ignored per project instruction.
