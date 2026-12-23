# P1 text-run extraction foundation

## Scope

This increment adds a first text-content contract between the DOM/computed-style
layer and the future inline formatter:

- `Document.TextRuns()` returns non-empty text nodes and visible `<br>` hard-break markers in rendered DOM tree order.
- Each run carries the modeled computed text-style subset: font family/size/weight,
  font style, line height, color, white-space, text alignment, text transform,
  and vertical alignment.
- Text is preserved verbatim, including whitespace. The inline formatter remains
  responsible for CSS whitespace collapsing, text transformation, shaping,
  line construction, wrapping, and glyph positions.
- Subtrees with `display:none`, text hidden by computed `visibility`, and
  metadata/script elements that do not paint their text are omitted. A descendant
  that explicitly restores `visibility:visible` remains eligible for a text run.

## Deliberate limitations

This is not inline layout and does not estimate glyph widths. It does not
normalize CSS font shorthand, perform font fallback, resolve font files, shape
complex scripts, collapse whitespace, create line boxes, or rasterize glyphs.
A run corresponds to one DOM text node; adjacent runs are not merged because
inline element boundaries may change style and shaping context.

## Validation

Regression tests are committed for DOM order, exact whitespace preservation,
inherited text style, local strong styling, display/visibility filtering, and
script/style omission.
Tests have not been executed in this GitHub editing session; local validation
remains pending:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

## Next increment

Build a bounded inline formatting context over these runs: whitespace
collapsing modes, explicit line-break opportunities, line-height resolution,
and measurable glyph advances supplied by an injected font-metrics interface.
Do not introduce a fake rune-width estimator or claim readable text rendering
until real font metrics and glyph rasterization are connected.
