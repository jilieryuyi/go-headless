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
