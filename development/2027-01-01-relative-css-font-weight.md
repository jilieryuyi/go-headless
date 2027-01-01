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
