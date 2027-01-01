# Relative CSS font-weight computation

**Source commits:** `9b705ab` (cascade implementation), `fb5f3d2` (tests).

- [x] Resolve `bolder` and `lighter` relative to the inherited computed weight.
- [x] Store resolved numeric computed values for variable OpenType `wght` axis application.
- [x] Cover ordinary declarations, nested inheritance, and `var()` substitution in existing `css_test.go`.
- [x] Add `TestCSSRelativeFontWeightBucketBoundaries` to the same test file for exact and fractional boundaries around 350, 550, and 750.
- [x] User root `debug.log` Blob SHA `894c2b113b2d78bfb00b29593d9a35c36bf93a33` confirms formatting, focused CSS/SFNT tests, and the full local suite command exited 0; the tested source commit was `8260d5adde80202147628b5d5759df9102389279`. Ignore CI results.

**Status:** Core implementation accepted by local tests; additional bucket-boundary regression added and awaits local validation.

```bash
gofmt -w css.go css_test.go
go test -p 1 . -run '^(TestCSSRelativeFontWeightComputesAgainstInheritedWeight|TestCSSWideKeywordsInitialAndUnset|TestCSSFontWeightCoordinatePreservesFractionalValues|TestSFNTFontSet.*)$' -count=1 -v -timeout=180s
```


## Variable-font integration follow-up — 2027-01-01

- [x] Add an end-to-end regression that computes nested CSS `bolder`/`lighter` values and passes the computed numeric weight into the variable OpenType `wght` coordinate resolver.
- [x] Extend the regression through `SFNTFontSet.ShapeText` and assert the resolved `wght` coordinate is retained on the shaped cluster for consistent layout/rasterization.
- [x] Reuse the existing `font_test.go`; no new test file.
- [ ] Run gofmt and focused CSS/SFNT tests locally; inspect root `debug*.log` and correlate the result with the exact source commit. Ignore CI results.

**Status:** IMPLEMENTED; local validation pending. The regression now checks both coordinate derivation and propagation through the actual SFNT font-set shaping path. Root `DEVELOPMENT_PLAN.md` still needs a compact update; previous attempts to replace its multi-megabyte contents failed at the GitHub API transport layer, so this focused development record remains the current progress ledger.


## CSS font-weight directional matching regression — 2027-01-01

- [x] Add a regression for CSS weight 450 where both 400 and 500 faces are available; CSS matching must prefer the higher face in the 400–500 interval regardless of registration order.
- [x] Reuse `font_test.go`; no additional test file.
- [ ] Run gofmt and the focused weight-matching and relative-weight integration tests locally; inspect root `debug*.log` and correlate results with the exact source commit. Ignore CI results.

**Status:** Regression committed; local validation pending.


## Fractional CSS font-weight range matching — 2027-01-01

- [x] Add an end-to-end matching regression for fractional request 450.5 with disjoint fractional ranges on both sides of the 400–500 interval.
- [x] Verify the lower-side range wins over a range above 500, independent of face registration order.
- [x] Exercise the selected face through `SFNTFontSet.ShapeText`, not only the internal face-order helper.
- [x] Reuse the existing `font_test.go`; no additional test file and no production-code change.
- [ ] Run gofmt and focused fractional/range matching tests locally; correlate root `debug*.log` with the exact source commit. Ignore CI results.

**Status:** Regression committed; local validation pending.

## CSS face descriptor versus variable-axis range — 2027-01-01

- [x] Add an integration regression for a variable font whose OpenType `wght` axis spans 100..900 while its CSS `@font-face` descriptor declares the narrower fractional range 450.5..550.5.
- [x] Verify a fractional request inside the CSS descriptor reaches the matching `wght` axis coordinate unchanged.
- [x] Verify requests outside the OpenType axis range are clamped to the actual `fvar` minimum and maximum, rather than the CSS face descriptor endpoints.
- [x] Reuse `font_test.go`; no additional test file and no production-code change.
- [ ] Run gofmt and focused CSS/SFNT tests locally; correlate root `debug*.log` with the exact source commit. Ignore CI results.

**Status:** Regression committed; local validation pending. This separates face eligibility metadata from the selected variable font's realizable axis range through the full `ShapeText` path.

## Local verification and empty-run axis filtering — 2027-01-01

- [x] User `debug.log` confirms `git pull` advanced from `fa79d9946` to tested commit `3f1755985`.
- [x] Full local `go test ./... -timeout=300s` passed.
- [x] Focused fractional descriptor / variable-axis tests passed, including all three `ShapeText` subcases.
- [x] Fixed an uncovered consistency gap: the empty-text fast path previously skipped per-face filtering of explicit variation coordinates, unlike non-empty shaping runs.
- [x] Apply `sfntVariationCoordinatesForFont` before style-derived coordinates in the empty-text path.
- [x] Add `TestSFNTFontSetEmptyTextFiltersUnsupportedVariationCoordinates` in existing `font_test.go`; compare empty and non-empty shaping with an unsupported `wght` override.
- [ ] Run gofmt and focused SFNT font-set tests locally; correlate root `debug*.log` with the exact source commit. Ignore CI results.

**Status:** Previous CSS/variable-axis regression is locally verified. Empty-run consistency fix and regression are committed and await local validation.
