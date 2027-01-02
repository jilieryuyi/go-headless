# CSS / Font Engine Extraction — Stage 0006

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IN_PROGRESS — cmap lookup moved; local validation pending.

## Delivered

### Font

- Added the reusable `font.GlyphIndex(cmap []byte, r rune, glyphCount uint16)` API.
- Moved the existing Unicode cmap directory selection and format 4, 10, 12, and 13 validation/lookup implementation into `font/cmap.go` without changing its lookup policy.
- The package API validates the Unicode scalar and nonzero glyph count independently of the browser container.
- Root `FontContainer.GlyphIndex` remains as the compatibility entry point. It reads the font metrics and cmap table, delegates to `font.GlyphIndex`, and maps package errors back to the existing `goheadless:` namespace.
- Added direct reusable-package coverage to the existing `font_test.go`; no test file was added.

## Commits

- `ffbc5d3fc710287a9da5869f86b5a4bbc5547417` — extract cmap glyph lookup into the font package.
- `67de6672a7e7e51dd5a4e8437c61994503e420b2` — preserve the root FontContainer wrapper through delegation.
- `d264f9c4f6c045a3b293461517aa544fa1947e3c` — add direct cmap API regression coverage.
- `58c88e2593aabfadc2b4b0339a3e06279d061074` — correct the format-12 fixture to include its complete 28-byte subtable.
- `2c905fceabfb75d45d2fecb85503a1df50044691` — remove duplicated wrapper documentation.

## Constraints

- Direct `main` branch only; retain root module and Go 1.23 target.
- Keep `font` independent from browser DOM and `css`.
- Reuse existing test files; do not add test files.
- Ignore CI results. Do not use shell output redirection.

## Next local commands

```bash
gofmt -w font/cmap.go font_metrics.go font_test.go
```

```bash
go test -p 1 . -run '^(TestFontEngineGlyphIndexOwnsCmapLookup|TestFontMetricsAndCmap|TestFontCmap.*|TestFontContainer.*)$' -count=1 -v -timeout=180s
```

```bash
go test -p 1 ./font -count=1 -v -timeout=180s
```

## Next migration

- Font: extract cmap format-14 variation-sequence lookup behind the reusable package API, then move the reusable font name-table and kerning parsers.
- CSS: define package-owned tokenizer token/value types before migrating comment, string, escape, and component-value scanning.
- Preserve root browser-facing wrappers until dependent shaping, font selection, and cascade code have migrated.
