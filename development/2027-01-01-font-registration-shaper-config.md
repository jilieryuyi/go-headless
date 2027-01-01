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


## Follow-up — keep variation coordinates aligned through fallback rasterization (2027-01-01)

- [x] Confirm the prior shaper-configuration regression, related font-set tests, and full `go test ./...` passed in root `debug.log` at pulled commit `b52713c`.
- [x] Attach the resolved per-face variation-coordinate map to each shaped SFNT cluster.
- [x] Make fallback rasterization prefer the cluster's exact variation instance, retaining the existing explicit rasterizer-coordinate and CSS-derived fallback behavior for other shapers.
- [x] Pass the configured shaper template through `SFNTFontSet.RasterizeShapedText`.
- [x] Extend the existing registration regression to assert that a non-default `wght` coordinate survives shaping.
- [x] Verify every shaped cluster owns an independent coordinate snapshot that is unaffected by later shaper-config or sibling-cluster mutation.
- [x] Verify cluster-specific coordinates override rasterizer-wide defaults when drawing already-shaped variable-font glyphs.
- [ ] Run gofmt and focused SFNT font-set / variable-font tests.
- [ ] Run the full local Go suite.
- [ ] Ignore CI results and verify the next root `debug*.log` against the exact pulled commit.

**Implementation commits:** `559f543` (cluster model), `f9bb1b2` (raster propagation), `5bd8d55` (regression assertion), `f121750` (per-cluster coordinate snapshot).

**Status:** Implementation and strengthened regression committed; local validation pending. The registration regression uses a synthetic `fvar` axis on the existing Go Regular fixture to check a non-default coordinate and per-cluster snapshot isolation. The existing gvar rasterization regression now also checks that cluster coordinates override conflicting rasterizer-wide defaults, producing the same pixels as the shaped variable-font instance. The root `DEVELOPMENT_PLAN.md` remains unchanged because the earlier multi-megabyte update path failed at the transport layer; this stage note is the incremental plan record.


**Follow-up implementation commits:** `67061d3` and `fa7ce6d` strengthen the existing registration regression with a synthetic `wght` axis and mutation-isolation checks; no new test file was added.

**Additional regression commit:** `d12ba26` adds the cluster-coordinate-versus-rasterizer-default outline assertion to the existing variable-font rasterization test.


## Follow-up — tolerate per-face variation-axis differences in fallback stacks (2027-01-01)

- [x] Recheck root `debug.log`: `go vet ./...`, the focused SFNT font-set / variation tests, and `go test ./... -timeout=300s` passed after pulling `93178bd7`.
- [x] Identify a mixed-stack compatibility gap: explicit variation coordinates configured on the primary shaper were forwarded unchanged to every fallback face, so a static fallback (or a variable face without that axis) could reject an otherwise valid fallback run.
- [x] Filter configured coordinates against the selected face's actual `fvar` axes before shaping; retain supported coordinates and discard unsupported tags for that face only.
- [x] Preserve the static-face path by returning nil when no configured axes apply, avoiding an unnecessary variable-outline call.
- [x] Add a regression to the existing `font_test.go` using a variable primary face and a static fallback face; verify shaping selects the fallback, drops its unsupported `wght` setting, and rasterizes successfully.
- [ ] Run gofmt and the focused fallback / variable-font tests.
- [ ] Run the full local Go suite.
- [ ] Ignore CI results; inspect every root `debug*.log` and correlate it with the exact pulled commit.

**Implementation commits:** `a82a045` (per-face axis filtering), `05ec925` (static-face nil semantics), `85ae5c4` (fallback regression).

**Status:** Implementation and regression committed to `main`; local validation pending. The existing direct `SFNTShaper` behavior remains unchanged: only `SFNTFontSet` filters settings for individual fallback faces, since axis availability differs legitimately across a font stack.


## Validation — per-face variation-axis fallback fix (2027-01-01)

- [x] Read the uploaded root `debug.log` (blob `bb7af83272f15424bb6f26ca467cc8fbf613668f`, 2,730 bytes).
- [x] Confirm the log pulled exactly `0f9177c455345a25503e3b34edb3ab3046eb5325`, covering the implementation, regression test, and this stage record.
- [x] `go vet ./...` passed.
- [x] `go test ./... -timeout=300s` passed across all packages.
- [x] The focused SFNT fallback / variation-coordinate tests passed, including `TestSFNTFontSetIgnoresVariationAxesMissingFromFallbackFace`.
- [x] `gofmt -w font_raster.go font_test.go` completed successfully.
- [x] CI results ignored as requested.


## Follow-up — retain the supported subset of mixed variation settings (2027-01-01)

- [x] Add a focused regression in the existing `font_test.go`: a fallback face exposing `wdth` but not `wght` must retain `wdth=125` while dropping `wght=650`.
- [x] Keep this as a helper-level fixture so the test isolates axis intersection independently of rasterizer outline behavior.
- [ ] Run gofmt and the focused variation/fallback tests.
- [ ] Run the full local Go suite after focused tests pass.
- [ ] Read all root `debug*.log` files and verify they include the resulting commit; ignore CI results.

**Implementation commit:** `b7f988f`.

**Status:** Regression committed to `main`; local validation pending.
