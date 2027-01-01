# SFNT oblique face metadata

Date: 2027-01-01

Status: IMPLEMENTED; focused local validation pending.

## Finding

SFNT face discovery read the OS/2 fsSelection ITALIC bit but ignored the OBLIQUE bit (bit 9). It also treated every oblique face as the CSS default 14-degree angle, even when the OpenType post table carried a more precise italicAngle.

## Delivery

- Read fsSelection OBLIQUE and map it to oblique style metadata.
- Convert the OpenType post italicAngle (clockwise) to the positive CSS oblique angle.
- Use the CSS default 14-degree angle when the post value is absent, zero, or outside the supported range.
- Keep OS/2 style-selection flags authoritative over contradictory subfamily-name hints.
- Retain subfamily-name inference for fonts without an OS/2 style-selection flag.
- Keep the regression in the existing font_test.go.

## Validation

The focused regression checks OBLIQUE independently of ITALIC, style matching, and conversion of a -12 degree OpenType post value to +12deg CSS oblique. Run after pulling the commit. CI results are ignored.

## Next test command

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^TestSFNTFontSetRecognizesOS2ObliqueSelectionBit$' -count=1 -v -timeout=180s
```
