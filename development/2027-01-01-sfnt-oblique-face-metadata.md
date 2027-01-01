# SFNT oblique face metadata

Date: 2027-01-01

Status: IMPLEMENTED; focused local validation pending.

## Finding

SFNT face discovery read the OS/2 fsSelection ITALIC bit but ignored the OBLIQUE bit (bit 9). Fonts that identify themselves as oblique through the OS/2 flag, while using a neutral or generic subfamily name, were consequently ranked as normal during CSS font-style matching.

## Delivery

- Read fsSelection OBLIQUE and map it to the default 14-degree oblique interval.
- Keep OS/2 style-selection flags authoritative over contradictory subfamily-name hints.
- Retain subfamily-name inference for fonts without an OS/2 style-selection flag.
- Keep the regression in the existing font_test.go.

## Validation

The new focused regression checks the OBLIQUE bit independently of ITALIC and verifies CSS style-match distances. Run the command below after pulling the commit. CI results are ignored.

## Next test command

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^TestSFNTFontSetRecognizesOS2ObliqueSelectionBit$' -count=1 -v -timeout=180s
```
