# Variable SFNT face matching

Date: 2027-01-01

Status: IMPLEMENTED; focused local validation pending.

## Finding

Variable SFNT fonts were shaped using CSS-derived wght/wdth coordinates, but face selection still treated them as a single static OS/2 weight and width. This could select a static face even when a variable face's fvar range exactly covered the requested CSS values.

## Delivery

- Read the fvar wght axis minimum/default/maximum into the face's CSS weight matching range.
- Read the fvar wdth axis minimum/default/maximum and convert percentage values to the internal CSS stretch scale.
- Preserve OS/2 metadata as the fallback when an axis is absent or outside supported CSS bounds.
- Keep CSS @font-face descriptors authoritative because registration applies its descriptor ranges after face discovery.
- Add the regression to the existing font_test.go; no new test file.

## Validation

The focused regression builds a variable face exposing wght 100..900 and wdth 75..125, then verifies that a request for weight 650 and stretch 115% ranks that face ahead of a static regular face. Local validation pending. CI results are ignored.

## Next test command

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTFontSetMatchesVariableWeightAndStretchRanges|TestSFNTFontSetMatchesCSSFamilyWeightAndStyle|TestSFNTFontSetRecognizesOS2ObliqueSelectionBit)$' -count=1 -v -timeout=180s
```
