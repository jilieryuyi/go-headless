# CSS unicode-range last-resort fallback

Date: 2027-01-01

Status: IMPLEMENTED; local validation pending.

## Finding

When every registered SFNT face excludes a grapheme through its CSS `unicode-range`, the eligible-face list is empty. The font-set shaper previously returned an error, aborting the text run and screenshot, even though the renderer already supports a last-resort `.notdef` glyph.

## Delivery

- Preserve unicode-range filtering for normal face selection.
- If at least one face is eligible but none contains the glyph, use the final eligible face's `.notdef` glyph as before.
- If no face is eligible, use the final configured SFNT face only as the last-resort `.notdef` source.
- Add a regression to the existing `font_test.go` that restricts two faces to `U+0041-005A`, shapes `g`, verifies `.notdef` comes from the final face, and rasterizes the shaped result.

## Acceptance

The excluded grapheme no longer aborts shaping or screenshot painting. Normal CSS unicode-range eligibility and fallback ordering remain unchanged.

## Validation

Pending user-local execution against the implementation commit. The current root `debug.log` is stale relative to the current `main` head and is not evidence for this change. CI results are ignored.

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTFontSetUsesLastResortWhenUnicodeRangesExcludeEveryFace|TestSFNTFontSetHonorsCSSUnicodeRange|TestSFNTFontSetRasterizeTextRendersLastResortNotdef)$' -count=1 -v -timeout=180s
```

