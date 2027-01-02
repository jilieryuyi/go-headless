# CSS / Font Engine Extraction — Stage 0004

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IN_PROGRESS — reusable primitives and aliases committed; local validation pending.

## Delivered

### CSS

- Added `css.TrimWhitespace`, implementing the CSS whitespace definition (TAB, LF, FF, CR, SPACE) without trimming Unicode whitespace such as NBSP.
- Replaced the root CSS whitespace helper implementation with a compatibility delegation to `css.TrimWhitespace`.
- Added regression coverage in the existing `css_default_test.go`.

### Font

- Added reusable `font.Metrics` and `font.VerticalMetrics` data types.
- Replaced root `FontMetrics` and `FontVerticalMetrics` definitions with type aliases, preserving the existing browser-facing API.
- Added alias and value-preservation coverage to the existing `font_test.go`.

## Commits

- `158d9e88331846d71766af1e4131c92723eb8faf` — font metric data types.
- `064ba74946f5870212622661f16cbcb5b8b8b046` — CSS whitespace primitive.
- `5e399874e235b78fd0db8aceb06a6447d965f8e8` — horizontal metric alias.
- `092bac317227cbf25b3d06fed35e4198f278752e` — vertical metric alias.
- `df501f1757324e94cf13a8f47b5e69855447d78e` — root CSS delegation.
- `7baa717c6815ee7e4316ee1ae0551b46352d6f2f` — CSS regression.
- `f6f9ecee17019601919ab4df714ec5ccd713c1c1` — Font regression.
- Latest follow-up commit adds the missing package import in `font_metrics.go`.

## Constraints

- Direct `main` branch only; root Go module and Go 1.23 compatibility retained.
- CSS and Font packages remain independent of browser DOM.
- Existing test files only; no new test files.
- Ignore CI results.

## Next local commands

```bash
gofmt -w css.go css_default_test.go css/whitespace.go font_metrics.go font_vertical.go font_test.go font/metrics.go
```

```bash
go test -p 1 . -run '^(TestCSSTrimWhitespaceUsesCSSWhitespaceOnly|TestCSSComputedStylePackageOwnsValuesDefensively|TestCSSHTMLNodeAdapterExposesDOMNeutralTree|TestFontMetricsAliasesReusablePackageTypes|TestFontContainer.*)$' -count=1 -v -timeout=180s
```

```bash
go test -p 1 ./css ./font -count=1 -v -timeout=180s
```

## Next migration

Move DOM-independent CSS tokenization/comment/string escape helpers behind exported package APIs with root compatibility wrappers. Continue extracting Font SFNT name and metrics table parsing into `/font`; then proceed to cmap. Keep DOM traversal, browser resource loading, and layout integration in the root package.
