# CSS unicode-range last-resort fallback

Date: 2027-01-01

Status: IN_PROGRESS; validation exposed a duplicate SFNTFontSet.RasterizeText declaration. The shaping fallback change is present, but the duplicate method must be removed before the focused test can compile.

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

The user's root `debug.log` for commit `9e81a2e7ddb39e292aef8dc34bd06fbf235c6ee0` records a compile failure: `SFNTFontSet.RasterizeText` was declared twice at `font_raster.go:619` and `font_raster.go:1723`. The duplicate earlier implementation is being removed; rerun the focused tests after this fix. CI results are ignored.

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTFontSetUsesLastResortWhenUnicodeRangesExcludeEveryFace|TestSFNTFontSetHonorsCSSUnicodeRange|TestSFNTFontSetRasterizeTextRendersLastResortNotdef)$' -count=1 -v -timeout=180s
```

