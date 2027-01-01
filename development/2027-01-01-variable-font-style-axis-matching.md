# Variable SFNT style-axis matching

Date: 2027-01-01

Status: IMPLEMENTED; focused local validation pending.

## Finding

Variable font shaping already maps CSS font-style to OpenType ital/slnt coordinates, but SFNT face selection did not account for those axes. A variable face supporting both upright and italic/slanted instances could be ranked as only its static OS/2 style.

## Delivery

- Track normal, italic, and oblique capabilities independently on SFNT face metadata.
- Read fvar ital ranges and recognize support for the normal (0) and italic (1) instances.
- Read fvar slnt ranges, convert OpenType slant coordinates to positive CSS oblique-angle ranges, and recognize a normal instance when the range crosses zero. Encode the negative test coordinate through a signed variable before writing its uint32 bit pattern.
- Resolve OS/2/subfamily static style metadata before initializing capability flags, then augment those flags with variable axes; this prevents an italic/oblique subfamily fallback from incorrectly retaining normal support.
- Rank a face by its best supported style capability, while preserving stable source order when two faces are equally suitable and preserving existing @font-face descriptor behavior.
- Add regression coverage to the existing font_test.go.

## Validation

The latest focused run pulled 68660a4 and passed variable weight/stretch plus the family, italic, OS/2-oblique, and shaper-registration tests. It exposed an incorrect expectation that a variable face must outrank an equally capable static normal face; stable source order is correct for that tie. The same review found a production metadata-ordering defect: subfamily-name style fallback ran after normal capability was initialized. The fallback now runs first, before variable-axis capabilities are added. Re-run the focused suite before marking this phase validated. CI results are ignored.

## Next test command

```bash
gofmt -w font_raster.go font_test.go
```

```bash
go test -p 1 . -run '^(TestSFNTFontSetMatchesVariableWeightAndStretchRanges|TestSFNTFontSetMatchesVariableItalicAndObliqueStyles|TestSFNTFaceStyleCapabilitiesFollowStaticSubfamilyFallback|TestSFNTFontSetMatchesCSSFamilyWeightAndStyle|TestSFNTFontSetPrefersRequestedItalicFace|TestSFNTFontSetRecognizesOS2ObliqueSelectionBit|TestSFNTFontRegistrationPreservesConfiguredShaper)$' -count=1 -v -timeout=180s
```

## Fractional CSS font-weight for variable wght axes

- [x] Preserve decimal CSS font-weight values when computing the OpenType wght coordinate; integer weight classes remain unchanged for face ranking.
- [x] Map normal/bold/bolder/lighter keywords and reject invalid, non-finite, or out-of-range values.
- [x] Add TestCSSFontWeightCoordinatePreservesFractionalValues to the existing font_test.go.
- [ ] Run gofmt and the focused fractional-weight and variable-style tests against the latest main commit.
- [ ] Inspect root debug.log and all debug*.log files after the run; correlate the test log with the exact commit.

**Status:** IMPLEMENTED; local validation pending. Production commit: 8452cd585d122eb2c597131b0d0a3284e5a2b0da. Regression commit: 6c14ea09e0372138878289c041ca0759241bf785.

**Next commands:**

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestCSSFontWeightCoordinatePreservesFractionalValues|TestSFNTFontSetMatchesVariableWeightAndStretchRanges|TestSFNTFontSetMatchesVariableItalicAndObliqueStyles|TestSFNTFontSetMatchesCSSFamilyWeightAndStyle)$' -count=1 -v -timeout=180s
```

## Fractional CSS font-stretch for variable wdth axes

- [x] Preserve fractional CSS font-stretch percentages when computing the OpenType `wdth` coordinate; retain integer width classes for face ranking.
- [x] Keep named stretch keywords mapped to their exact CSS percentages, including half-percentage values.
- [x] Add `TestCSSFontStretchCoordinatePreservesFractionalValues` to the existing `font_test.go`.
- [ ] Run gofmt and focused fractional stretch, variable-axis, and font fallback tests against the latest main commit.
- [ ] Inspect every root `debug*.log` file and correlate the next test result with the exact source commit.

**Status:** IMPLEMENTED; local validation pending. The previous root `debug.log` validates the fractional-weight increment at its parent source revision, but does not validate this fractional-stretch change. Ignore CI results.


## Fractional CSS @font-face font-weight descriptors

- [x] Parse fractional single-value and two-value `font-weight` descriptors without truncating their bounds.
- [x] Preserve exact descriptor bounds for face-range matching while retaining integer compatibility metadata for existing face selection helpers.
- [x] Use fractional CSS request weights when ranking descriptor ranges and preserve variable-font axis bounds as floating-point values.
- [x] Add `TestCSSFontWeightRangeCoordinatesPreserveFractions` to the existing `font_test.go`.
- [ ] Run gofmt and focused descriptor parsing, font-family matching, variable-axis, and fallback tests against the latest main commit.
- [ ] Inspect every root `debug*.log` file and correlate results with the exact tested commit.

**Status:** IMPLEMENTED; local validation pending. CI results are ignored.


## Fractional CSS @font-face font-stretch descriptors

- [x] Parse fractional percentage single values and ranges while retaining named stretch keywords.
- [x] Preserve exact CSS percentage bounds in face metadata and rank matches using fractional requests.
- [x] Keep integer width-class fields for existing compatibility helpers and preserve exact variable wdth-axis bounds.
- [x] Remove an obsolete integer weight local left behind by the previous exact-weight ranking change; the reported build failure was caused by this unused declaration.
- [x] Add fractional descriptor parsing and directional matching coverage to the existing font_test.go.
- [ ] Run gofmt and focused fractional weight/stretch descriptor, variable-axis, and fallback tests against the latest main commit.
- [ ] Inspect every root debug*.log file and correlate results with the exact tested commit.

**Status:** IMPLEMENTED; local validation pending. The latest test log failed to compile at font_raster.go:1983 because the old integer weight local was no longer used after switching to exact weight coordinates. The local is removed in this increment. CI results are ignored.


## CSS font-stretch percentage domain and exact face selection

- [x] Align CSS font-stretch parsing with the non-negative percentage domain: accept 0% and finite percentages above 1000%, while rejecting negative and non-finite values.
- [x] Preserve exact percentages for variable wdth-axis coordinates and descriptor range matching.
- [x] Saturate legacy integer compatibility metadata safely and avoid using its zero sentinel for a valid 0% descriptor.
- [x] Add an end-to-end same-family registration test proving fractional descriptor bounds determine the selected face, plus parser-domain tests in the existing font_test.go.
- [ ] Run gofmt and focused CSS stretch parser, descriptor matching, variable-axis, and fallback tests against the latest main commit.
- [ ] Inspect all root debug*.log files and verify the tested source revision.
 
**Status:** IMPLEMENTED; local validation pending. CI results are ignored.


## Zero and unbounded CSS/OpenType font-stretch ranges

- [x] Inspect root `debug.log` blob `6d4ca0675ddd0e3a35e8c46e6615bf1c833cd692`: formatting passed, but the focused test command failed to compile because the new percentage-domain test still used the old two-result signature of `cssFontStretchRangeCoordinates`.
- [x] Correct the test to receive minimum, maximum, and validity; retain this compile regression in the existing `font_test.go`.
- [x] Fix a production metadata ambiguity: a legitimate exact `0%..0%` stretch range was indistinguishable from unset metadata and was overwritten by the legacy integer fallback (0.5%). Track whether exact stretch bounds were explicitly populated.
- [x] Accept zero and finite unbounded values on variable OpenType `wdth` axes, and use the overflow-safe compatibility conversion instead of rejecting zero or imposing an arbitrary 2000% cap.
- [x] Add registration and variable-axis regressions for exact zero and a 2500.25% upper bound in the existing `font_test.go`.
- [ ] Run gofmt and focused font-stretch, variable-axis, descriptor matching, and fallback tests locally; inspect every root `debug*.log` and correlate results with the exact source commit. Ignore CI results.

**Status:** IMPLEMENTED; local validation pending. Production commit: `0863cc8`; test commits: `21d8884`, `8a7c831`. The previous debug log predates these changes and is not validation for them.


## Zero-percent stretch ranking and variable-axis fixture correction

- [x] Inspect the latest root `debug.log` (blob `5069a346dc07571f412c4ebaddb78bcb459d2433`): formatting passed; the stretch descriptor and fallback tests passed, while two older expectations contradicted the newly supported zero/unbounded domain and the new fvar fixture omitted its required axis name ID.
- [x] Update legacy parser expectations for `0%` and `1000.1%`; set the variable `wdth` axis name ID to valid custom ID 256.
- [x] Fix a production selection defect: range-distance helpers treated a zero lower bound and zero request as missing metadata, silently substituting normal 100% stretch. Preserve valid zero values and use normal only for negative/non-finite invalid inputs.
- [x] Add direct distance regressions distinguishing exact `0%` from normal `100%`, in the existing `font_test.go`.
- [ ] Run gofmt and focused CSS stretch, zero/unbounded variable-axis, descriptor ranking, and fallback tests against the latest main commit. Inspect all root `debug*.log` and correlate with the tested source revision. Ignore CI results.

**Status:** IMPLEMENTED; local validation pending. Production commit: `c4af8b4`; test commits: `7234ffc`, `e185e7c`. The previous log validates commit `135a5f1` only and does not validate these fixes.


## Legacy CSS font-stretch parser consistency

- [x] Confirm the legacy single-value cssFontStretchValue parser was the only remaining stretch parser enforcing the obsolete 0 < percentage <= 1000 range.
- [x] Delegate its accepted single-value syntax and numeric domain to cssFontStretchRangeCoordinates, retaining rejection of descriptor ranges and unitless values.
- [x] Reuse cssFontStretchCompatibilityValue so zero, fractional, and unbounded values use the same overflow-safe legacy representation as the main parser.
- [x] Add TestCSSFontStretchValueMatchesNonNegativePercentageDomain to the existing font_test.go, covering zero, fractional, unbounded, named, malformed, and range inputs.
- [ ] Run gofmt and the focused CSS stretch parser, variable-axis, face-ranking, and fallback tests against the latest main commit; inspect every root debug*.log and correlate the log revision. Ignore CI results.

**Status:** IMPLEMENTED; local validation pending. Production commit: 7879806c67e0b65afd99e064a3ea2495a51e1f2b; regression commit: 46b824e80e419a410db6ca53eb025b70215f6d4d. CI results are ignored.
