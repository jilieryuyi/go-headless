# P1 font shaping and line-metric contract

## Scope

This increment defines the boundary between inline formatting and a real font
backend:

- `TextShaper.ShapeText(text, style)` returns shaped clusters and font metrics.
- Each `ShapedCluster` carries the exact text represented, a measured CSS-pixel
  advance, and whether a legal soft-wrap opportunity follows it.
- `ShapedText` carries ascent, descent, and line gap from the selected font.
- `ValidateShapedText` rejects mismatched cluster text, empty clusters, and
  negative/non-finite advances or metrics.
- `ResolveTextLineHeight` resolves `normal` from font metrics, unitless
  multipliers against computed px font size, and px lengths.

## Deliberate limitations

No concrete font backend is selected or bundled yet. This is an interface and
validation contract, not a claim that the browser can shape or draw text.
Font fallback, OpenType shaping, bidi run segmentation, script/language-aware
line breaking, glyph rasterization, and line-box placement remain unimplemented.
Percent/em/rem line-height values are rejected unless the computed-style layer
resolves them to supported px or unitless forms first.

No rune-count or average-character-width approximation is used.

## Validation

Tests cover exact cluster reconstruction, invalid metrics, normal/unitless/px
line-height resolution, and unsupported values. Tests have not been executed
in this GitHub editing session; local validation remains pending:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

## Next increment

Implement a bounded line builder consuming `InlineTextItem` and a caller-
provided `TextShaper`. It should wrap only at the provider's legal break
opportunities, honor hard breaks and `AllowSoftWrap`, and emit line fragments
with measured positions and resolved line heights.
