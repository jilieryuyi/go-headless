# Preserve custom OpenType shaping configuration across CSS font registration — 2027-01-01

## Plan

- [x] Inspect the root `debug*.log` files and verify the GVAR raster regression result against the pulled source commit.
- [x] Reuse the existing `font_test.go`; do not add a separate test file.
- [x] Preserve the configured `SFNTShaper` (script, language, alternate feature tags, and explicit variation coordinates) when CSS `@font-face` registrations promote a single-face renderer into an `SFNTFontSet`.
- [x] Carry that configuration forward when extending an existing page-owned font set.
- [ ] Run gofmt and the focused registration regression.
- [ ] Run related SFNT font-set, CSS @font-face, shaping-feature, and variation-coordinate regressions.
- [ ] Run the full local Go suite after focused tests pass.
- [ ] Ignore CI results; correlate root `debug*.log` files with the exact pulled source commit.

## Diagnosis

`applySFNTFontRegistrations` converted a configured single-font `SFNTShaper` into an `SFNTFontSet`, but the set retained only font faces. Its subsequent shaping runs constructed fresh default `SFNTShaper` values. This silently discarded script/language selection, alternate feature tags, and explicit variation coordinates whenever CSS font registrations were applied.

## Implementation

- Store the configured shaper template on `SFNTFontSet`.
- Reuse the template for every face run, replacing only the active font and merging CSS-derived variation axes with explicit coordinates.
- Preserve the template when appending further registered faces.
- Add a regression to the existing `font_test.go` covering initial registration and subsequent font-set extension.

**Status:** Code and regression test committed to `main`; local validation pending. No CI result is used as acceptance evidence.
