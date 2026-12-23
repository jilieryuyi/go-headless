# P1 text lines attached to block layout

## Scope

`Document.LayoutWithTextShaper` and `Page.LayoutWithTextShaper` now run the existing block layout and attach measured `TextLine` geometry to eligible `LayoutBox` values.

- Uses each layout box's actual content width.
- Reuses the caller-supplied `TextShaper`; no font backend or glyph-width approximation is introduced.
- Preserves nested inline element styles and explicit `<br>` breaks.
- Exposes line fragments, measured widths, baselines, and vertical positions through `LayoutBox.TextLines`.
- Page-level entry point uses the page document lock while taking the layout/style snapshot.

## Deliberate boundary

A box containing block children is not assigned a flattened text stream. Its inline content before and after block descendants cannot yet be placed correctly because the current `LayoutBox` model has no interleaved inline-flow group slots. Such boxes remain without `TextLines`; their child block boxes are processed independently. This avoids silently joining text across block boundaries or claiming mixed-flow support.

The method only exposes geometry. Text is not yet emitted into the display list or rasterized.

## Validation

Tests cover content-width-driven integration, nested inline style boundaries, hard breaks, mixed block-content isolation, and nil-shaper rejection. Tests have not been run in this GitHub editing session; local validation remains pending:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

## Next increment

Represent inline-flow groups interleaved with block children, then incorporate their line heights into block content-height and sibling-flow calculations. After that, add text paint commands and connect them to rasterization.
