# Variable SFNT style-axis matching

Date: 2027-01-01

Status: IMPLEMENTED; regression fixture corrected, focused local validation pending.

## Finding

Variable font shaping already maps CSS font-style to OpenType ital/slnt coordinates, but SFNT face selection did not account for those axes. A variable face supporting both upright and italic/slanted instances could be ranked as only its static OS/2 style.

## Delivery

- Track normal, italic, and oblique capabilities independently on SFNT face metadata.
- Read fvar ital ranges and recognize support for the normal (0) and italic (1) instances.
- Read fvar slnt ranges, convert OpenType slant coordinates to positive CSS oblique-angle ranges, and recognize a normal instance when the range crosses zero. Encode the negative test coordinate through a signed variable before writing its uint32 bit pattern.
- Rank a face by its best supported style capability, while preserving the existing static-face and @font-face descriptor behavior.
- Add regression coverage to the existing font_test.go.

## Validation

The previous debug.log pulled bcc806a but ran only the prior family/italic/OS2-oblique tests. It did not execute TestSFNTFontSetMatchesVariableWeightAndStretchRanges; that test remains unverified. The latest focused run exposed invalid test-fixture axis name IDs (zero); both synthetic fvar fixtures now assign valid custom name IDs. Re-run the focused suite before marking this phase validated. CI results are ignored.

## Next test command

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTFontSetMatchesVariableWeightAndStretchRanges|TestSFNTFontSetMatchesVariableItalicAndObliqueStyles|TestSFNTFontSetMatchesCSSFamilyWeightAndStyle|TestSFNTFontSetRecognizesOS2ObliqueSelectionBit)$' -count=1 -v -timeout=180s
```
