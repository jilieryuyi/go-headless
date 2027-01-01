# GVAR raster-coverage regression fixture sensitivity — 2027-01-01

## Evidence

- Root `debug.log` Blob SHA: `682b55e51db58f31f6517d18f67a5ddec0ff888f`.
- `go vet ./...`: exit 0.
- `go test ./... -timeout=300s`: exit 1.
- Failure: `TestSFNTRasterizerAppliesVariationCoordinatesToShapingAndOutlines`, reporting that variation coordinates changed neither raster bounds nor coverage.
- The same regression independently verifies that `GlyphOutlineAtVariation` changes the outline. The shared phantom-metrics fixture uses small deltas intended for metric tests, not a robust raster-coverage stimulus.

## Change

- Reuse the existing `font_test.go`; no new test file.
- Give this raster-specific test a dedicated GVAR tuple with a larger asymmetric contour Y delta.
- Preserve its X and phantom-point deltas so the existing varied-advance assertion remains meaningful.
- Leave the shared phantom-metrics fixture unchanged because other metric and composite tests depend on it.

## Validation

- [ ] Run `gofmt -w font_test.go`.
- [ ] Run `go test -p 1 . -run '^TestSFNTRasterizerAppliesVariationCoordinatesToShapingAndOutlines$' -count=1 -v -timeout=180s`.
- [ ] Run related GVAR phantom-metric and variation-coordinate regressions.
- [ ] Inspect every root `debug.log` and `debug*.log`; record each Blob SHA and correlate the pulled source revision with the exact implementation commit.
- [ ] Ignore CI results.

**Status:** Fixture sensitivity correction committed; local validation pending. This does not claim the rasterizer production path is fixed. If the focused test still reports identical coverage, investigate variation-coordinate propagation and outline-to-edge conversion before changing production code.

## Repository plan note

The existing root `DEVELOPMENT_PLAN.md` is approximately 4.1 MB. Both the normal contents update and Git-blob upload attempts failed at the transport layer before producing a commit. This stage note preserves the incremental plan without truncating or replacing the existing development history. The root plan remains to be synchronized when the large-file update path is available.


## Follow-up diagnosis — 2027-01-01

The larger GVAR tuple still failed the raster comparison, but inspection identified a fixture mismatch rather than a missing production variation handoff:

- The shared fvar fixture defines `wght` min=0, default=100, max=200.
- The test used an empty CSS font-weight style. The rasterizer correctly resolves the CSS initial weight (400), then clamps it to this fixture's maximum (200).
- The supposedly static raster therefore used the same normalized `wght=+1` instance as the explicitly varied raster (`wght=200`), making identical masks expected.
- Direct `GlyphOutline` uses the actual fvar default (100), which is why its comparison did not expose this raster-test setup error.

**Correction:** set the raster test's baseline `TextStyle.FontWeight` to `100`, matching the fixture's fvar default. The explicit rasterizer `VariationCoordinates["wght"]=200` still takes precedence for the varied render. No production behavior is changed.

- [x] Correct the baseline style to match fvar default weight.
- [ ] Run gofmt and the focused raster variation regression.
- [ ] Run related GVAR outline/phantom metric and variation-coordinate tests.
- [ ] Inspect all root `debug*.log` files and correlate their pulled revision with the implementation commit.

**Status:** Root cause identified; test correction committed, local validation pending.


## Follow-up — preserve custom OpenType shaping configuration across CSS font registration (2027-01-01)

- [x] Confirm the GVAR raster-coverage regression passes in the user log pulled at commit `0364a323`; the log does not contain a full-suite run.
- [x] Reuse the existing `font_test.go`; do not add a separate test file.
- [x] Preserve the configured `SFNTShaper` (script, language, alternate feature tags, and explicit variation coordinates) when CSS `@font-face` registrations promote a single-face renderer into an `SFNTFontSet`.
- [x] Carry that configuration forward when extending an already page-owned font set with additional downloaded faces.
- [ ] Run gofmt and the focused registration regression.
- [ ] Run related SFNT font-set, CSS @font-face, shaping-feature, and variation-coordinate regressions.
- [ ] Run the full local Go suite after focused tests pass.
- [ ] Ignore CI results; correlate root `debug*.log` files with the exact pulled source commit.

**Status:** Implementation and regression test committed; local validation pending. This fixes configuration loss at the transition from a configured single-font shaper to a page-local multi-font fallback set.
