# Browser integration for ordered SFNT font fallback — 2027-01-01

- [x] Add `WithSFNTFontSet(*SFNTFontSet)` so Browser screenshot rendering can use ordered TrueType/OpenType fallback fonts.
- [x] Configure the same font-set instance as both TextShaper and TextRasterizer, preserving CSS family/style/weight matching and per-grapheme face identity through layout and paint.
- [x] Reject nil and empty font sets; keep the existing `WithSFNTFont` API unchanged.
- [x] Add the option regression to the existing `font_test.go`; no new test file or dependency.
- [ ] Run gofmt and focused font-set/browser-option tests locally; inspect all root `debug.log` and `debug*.log` files and correlate results to the exact source commit. Ignore CI results.

**Status:** IMPLEMENTED; local validation pending. This closes the Browser configuration gap between the existing mixed-script SFNT fallback engine and ordinary screenshot rendering. CSS `@font-face` resource discovery/loading remains separate work.

**Implementation commits:**
- `785ed267549cc5a62e3a3ca25ed60a43e1c0bdd2` — production Browser option.
- `5f8ee470564345c688ef7de6b68007b2d55bc8ae` — focused regression.

**Next focused commands:**

```bash
gofmt -w browser.go font_test.go
go test -p 1 . -run '^(TestWithSFNTFontSetConfiguresMatchedFallbackBackends|TestSFNTFontSet.*|TestSFNTGrapheme.*|TestCSSFontFamilyList.*|TestSFNTShaper.*|TestSFNTRasterizer.*|TestFontContainer.*|TestLayoutWithTextShaper.*)$' -count=1 -v -timeout=180s
```
