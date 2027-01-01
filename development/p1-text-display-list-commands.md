# P1 text display-list commands

## Scope

Added `PaintText` and `Document.DisplayListWithTextShaper` / `Page.DisplayListWithTextShaper`. The shaping-backed path emits one paint command per measured text fragment with its viewport rectangle, baseline, CSS text style, and color. Inline groups are interleaved with block-child paint traversal using their `BeforeChildIndex`, preserving the sequence: parent background/border, preceding inline text, block child background/border and descendants, then following inline text.

The existing `DisplayList` API remains text-free and unchanged in behavior. The new API requires a caller-supplied `TextShaper`; it does not invent a font backend or rasterize glyphs. `PaintText` carries shaped cluster text and metrics for a future raster backend.

## Validation

Added tests for text/block paint ordering, baseline/style metadata, and the legacy text-free API. Tests have not been run in this editing session; local validation is pending:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

## Next increment

Implement a raster backend that consumes backgrounds, borders, and text commands, beginning with deterministic color parsing, clipping, and a real font/glyph rasterizer supplied through the shaping boundary.
