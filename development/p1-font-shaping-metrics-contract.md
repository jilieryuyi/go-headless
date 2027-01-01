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

## Real-font integration baseline

The font test module uses the Go Fonts family from
`golang.org/x/image/font/gofont` as reproducible real TrueType fixtures.
The family includes regular, bold, italic, medium, monospace, and small-caps
variants. The fonts were created for the Go project by Bigelow & Holmes and
are distributed under a BSD-style license; the upstream font distribution's
notice and disclaimer remain part of the dependency. Tests consume fixtures
directly from the Go module, avoiding duplicated binary font assets here.

The table-driven integration regression runs the same assertions against 12
family variants. It verifies SFNT directory parsing, font metrics, Unicode
cmap mapping, hmtx advances, `SFNTShaper.ShapeText` cluster/glyph consistency,
and non-empty outline rasterization. This is a real-font family baseline, not
yet an OpenType complex-shaping conformance corpus: these fixtures do not
establish coverage for all GSUB/GPOS script, language, mark, cursive, or
variable-font behaviors. Those cases remain explicit follow-up work and must
use independently licensed fixtures with documented provenance.

## DejaVu Sans OpenType integration fixture

The complex-shaping fixture is DejaVu Sans from
`github.com/go-fonts/dejavu/dejavusans` at module version `v0.3.2`.
The upstream project distributes the Go wrapper under BSD-3-Clause and the
font under the DejaVu font license; both upstream notices remain applicable.
The fixture is imported as an embedded Go package, so no font binary is copied
into this repository.

The integration test verifies that the real font contains both GSUB and GPOS
tables, shapes the standard-ligature sample `office`, validates source-cluster
preservation, and requires the substitution to reduce the output cluster count.
This provides an initial real GSUB path check. It does not yet independently
assert GPOS pair/mark/cursive positioning, language-system alternatives, or
variable-font behavior; those remain separate corpus and reference-output work.

The test module directly requires `github.com/go-fonts/dejavu v0.3.2`; its `dejavusans` subpackage is the embedded DejaVu Sans fixture used by the integration test.
