# SFNT oblique face metadata

Date: 2027-01-01

Status: IMPLEMENTED; focused local validation pending.

## Finding

SFNT face discovery reads the OS/2 fsSelection OBLIQUE bit and derives CSS oblique angles from the OpenType post italicAngle. The first local validation attempt exposed a compile-time constant-conversion error in the regression fixture, not in the production parser.

## Delivery

- Read fsSelection OBLIQUE and map it to oblique style metadata.
- Convert the OpenType post italicAngle (clockwise) to the positive CSS oblique angle.
- Use the CSS default 14-degree angle when the post value is absent, zero, or outside the supported range.
- Keep OS/2 style-selection flags authoritative over contradictory subfamily-name hints.
- Retain subfamily-name inference for fonts without an OS/2 style-selection flag.
- Encode the negative 12-degree fixture through a signed runtime variable before writing its uint32 bit pattern, avoiding an invalid constant conversion.
- Keep the regression in the existing font_test.go.

## Validation

The previous focused run reached commit c546c2b and failed to compile at the negative-angle fixture. The fixture conversion has now been corrected. The focused test must be rerun; CI results are ignored.

## Next test command

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTFontSetRecognizesOS2ObliqueSelectionBit|TestSFNTFontSetMatchesCSSFamilyWeightAndStyle|TestSFNTFontSetPrefersRequestedItalicFace)$' -count=1 -v -timeout=180s
```
