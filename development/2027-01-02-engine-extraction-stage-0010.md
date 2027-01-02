# CSS / Font Engine Extraction — Stage 0010

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IMPLEMENTED — local validation pending.

## Delivered

### CSS

- Moved the reusable `FontFaceSource` and `FontFace` descriptor data contracts into `github.com/jilieryuyi/go-headless/css`.
- Kept root `CSSFontFaceSource` and `CSSFontFace` source-compatible through type aliases.
- The existing browser stylesheet parser continues to populate the same fields and source ordering; parsing and resource loading are intentionally not moved in this stage.

### Font

- Moved OpenType VORG table version, record-array, glyph-domain, and sorted-record validation into `font.ParseVerticalOrigin`.
- Kept `FontContainer.GlyphVerticalOriginY` as the browser-facing adapter.
- Preserved the TrueType glyf/vmtx vertical-origin path; CFF VORG parsing delegates to the reusable font package and translates the historical error prefix.

## Constraints

- Direct `main` branch only; retain the root module and Go 1.23 target.
- `css` and `font` remain independent of the browser root package.
- Reuse existing test files; do not add test files.
- Ignore CI results. Do not use shell output redirection.

## Local validation pending

```bash
gofmt -w css/font_face.go css.go font/vorg.go font_vertical.go
go test -p 1 . -run '^(TestCSSFontFace.*|TestFont.*Vertical.*|TestFontContainer.*Vertical.*)$' -count=1 -v -timeout=180s
go test -p 1 ./css ./font -count=1 -v -timeout=180s
```

The complete `go test -p 1 ./... -json -timeout=300s` suite remains the final acceptance check after focused tests. Inspect every root `debug*.log` and correlate it with the exact source commit. CI results are ignored.

## Next migration

- CSS: move the tokenizer's token/value model into `css`, then move scanner/tokenization routines while retaining root wrappers until selectors and cascade consume package-owned types.
- Font: continue with independent SFNT table parsers and immutable face/table ownership before extracting stateful shaping and rasterization.
