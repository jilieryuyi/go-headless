# CSS unicode-range last-resort fallback

Date: 2027-01-01

Status: IMPLEMENTED; the focused local regression suite passed against commit `7274ae0932536c0a71129d7c074615506419848c`. Follow-up hardening isolates each excluded grapheme so GSUB/GPOS cannot merge or reposition last-resort glyphs.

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

The user's root `debug.log` first recorded a duplicate `SFNTFontSet.RasterizeText` declaration for commit `9e81a2e7ddb39e292aef8dc34bd06fbf235c6ee0`; that compile failure was fixed in `afe3e75845c08d910ae46bea262c5c9d0deddcb4`. The next log, after pulling that commit, showed the all-ranges-excluded regression still emitted the fallback face's normal cmap glyph (ID 74). The shaping fallback explicitly emits glyph ID 0 with the final face's glyph-zero advance. A follow-up hardening change isolates each excluded grapheme and obtains only face metrics through an empty shaping pass; it does not run cmap/GSUB/GPOS on the ineligible text, ensuring one deterministic `.notdef` cluster per excluded grapheme. The user's root `debug.log` confirmed all three focused tests passed against `7274ae0932536c0a71129d7c074615506419848c`. CI results are ignored.

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTFontSetUsesLastResortWhenUnicodeRangesExcludeEveryFace|TestSFNTFontSetHonorsCSSUnicodeRange|TestSFNTFontSetRasterizeTextRendersLastResortNotdef)
```

The grapheme-isolation hardening is committed separately; rerun the same focused tests against that commit before marking this phase accepted.

 -count=1 -v -timeout=180s
```

The grapheme-isolation hardening is committed separately; rerun the same focused tests against that commit before marking this phase accepted.

