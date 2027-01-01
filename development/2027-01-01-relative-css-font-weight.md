# Relative CSS font-weight computation

**Source commits:** `9b705ab` (cascade implementation), `fb5f3d2` (tests).

- [x] Resolve `bolder` and `lighter` relative to the inherited computed weight.
- [x] Store resolved numeric computed values for variable OpenType `wght` axis application.
- [x] Cover ordinary declarations, nested inheritance, and `var()` substitution in existing `css_test.go`.
- [ ] Run focused tests locally and inspect root `debug*.log` against the exact source commit. Ignore CI results.

**Status:** Implemented; local validation pending.

```bash
gofmt -w css.go css_test.go
go test -p 1 . -run '^(TestCSSRelativeFontWeightComputesAgainstInheritedWeight|TestCSSWideKeywordsInitialAndUnset|TestCSSFontWeightCoordinatePreservesFractionalValues|TestSFNTFontSet.*)$' -count=1 -v -timeout=180s
```
