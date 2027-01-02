# CSS / Font Engine Extraction — Stage 0007

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IN_PROGRESS — cmap format-14 lookup moved; local validation pending.

## Delivered

### Font

- Added reusable `font.GlyphIndexForVariation(cmap []byte, r, selector rune, glyphCount uint16)`.
- Moved cmap format-14 Unicode Variation Sequence directory selection, payload-boundary validation, default UVS range validation, non-default glyph validation, and lookup into `font/cmap_variation.go`.
- The package implementation delegates base-character mapping to the package-owned `GlyphIndex` API.
- Root `FontContainer.GlyphIndexForVariation` remains source-compatible and delegates to the package implementation after obtaining the font glyph count and cmap table.
- Error prefixes are `font:` inside the reusable package and are mapped to `goheadless:` by the root facade.
- Added direct package API coverage to the existing `font_test.go`; no new test file was created.

## Commits

- `4a6e56c41352b958af7479e6208778d229b2f774` — extract cmap format-14 lookup.
- `dd8c428c044ed768f9a058412f62f6908b50cbb2` — delegate root variation lookup to the font package.
- `d7da8740c0dd8d8168901b3e7e8a3db4500d9bc8` — add direct reusable-package regression test.

## Constraints

- Direct `main` branch only; retain root module and Go 1.23 target.
- Keep `font` independent from browser DOM and `css`.
- Reuse existing test files; do not add test files.
- Ignore CI results. Do not use shell output redirection.

## Next local commands

```bash
gofmt -w font/cmap_variation.go font_metrics.go font_test.go
```

```bash
go test -p 1 . -run '^(TestFontEngineGlyphIndexForVariationOwnsFormat14Lookup|TestFontCmap14.*|TestGlyphIndexForVariation.*|TestFontMetricsAndCmap|TestFontCmap.*)$' -count=1 -v -timeout=180s
```

```bash
go test -p 1 ./font -count=1 -v -timeout=180s
```

## Next migration

- Font: move reusable name-table parsing and legacy kerning parsing into package APIs, preserving current browser-facing names and metrics wrappers.
- CSS: establish package-owned tokenizer token/value structures before migrating scanner routines.
- Keep root compatibility wrappers while shaping, CSS font selection, and rendering consumers are migrated.
