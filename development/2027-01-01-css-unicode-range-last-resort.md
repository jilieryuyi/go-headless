# CSS unicode-range last-resort fallback

Date: 2027-01-01

Status: IN_PROGRESS; duplicate method compile failure is fixed. Focused validation then exposed that selecting the last face still shaped the original scalar through cmap (normal glyph 74) instead of explicitly emitting glyph zero.

## Finding

When every registered SFNT face excludes a grapheme through its CSS `unicode-range`, the eligible-face list is empty. The font-set shaper previously returned an error, aborting the text run and screenshot, even though the renderer already supports a last-resort `.notdef` glyph.

## Delivery

- Preserve unicode-range filtering for normal face selection.
- If at least one face is eligible but none contains the glyph, use the final eligible face's `.notdef` glyph as before.
- If no face is eligible, use the final configured SFNT face only as the last-resort `.notdef` source, and force shaped visible clusters to glyph ID 0 with that face's actual `.notdef` horizontal advance.
- Add a regression to the existing `font_test.go` that restricts two faces to `U+0041-005A`, shapes `g`, verifies `.notdef` comes from the final face, and rasterizes the shaped result.

## Acceptance

The excluded grapheme no longer aborts shaping or screenshot painting. Normal CSS unicode-range eligibility and fallback ordering remain unchanged.

## Validation

The user's root `debug.log` first recorded a duplicate `SFNTFontSet.RasterizeText` declaration for commit `9e81a2e7ddb39e292aef8dc34bd06fbf235c6ee0`; that compile failure was fixed in `afe3e75845c08d910ae46bea262c5c9d0deddcb4`. The next log, after pulling that commit, showed the all-ranges-excluded regression still emitted the fallback face's normal cmap glyph (ID 74). The shaping fallback now explicitly rewrites visible clusters to glyph ID 0 and uses the final face's glyph-zero advance. Rerun the focused tests below. CI results are ignored.

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTFontSetUsesLastResortWhenUnicodeRangesExcludeEveryFace|TestSFNTFontSetHonorsCSSUnicodeRange|TestSFNTFontSetRasterizeTextRendersLastResortNotdef)$' -count=1 -v -timeout=180s
```

