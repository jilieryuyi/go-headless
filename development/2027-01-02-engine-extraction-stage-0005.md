# CSS / Font Engine Extraction — Stage 0005

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IN_PROGRESS — parser ownership moved; local validation pending.

## Delivered

### Font

- Moved horizontal font-wide metrics parsing from the browser package into `font.ParseMetrics`.
- Moved vertical font-wide metrics parsing into `font.ParseVerticalMetrics`.
- Root `FontContainer.Metrics` and `FontContainer.VerticalMetrics` now retrieve their SFNT table slices and delegate parsing to the reusable package.
- Preserved the browser-facing `FontMetrics` and `FontVerticalMetrics` aliases and existing error namespace.
- Added direct parser regression coverage to the existing `font_test.go`.

### CSS

- The independent `css` package owns `CSSNumber`, `TrimWhitespace`, `IsWhitespace`, and `ComputedStyle`; root helpers `CSSNumber`, `trimCSSWhitespace`, and `isCSSWhitespace` delegate to the package.
- Added exhaustive byte-range coverage for `css.IsWhitespace` in the existing `css_default_test.go`.
- This stage deliberately did not move declaration parsing or tokenization yet: those routines share substantial selector/stylesheet internal state, so the next extraction should establish explicit package-owned token and declaration types rather than copy implementation fragments.

## Commits

- `122dedd8b252dee925344788852bf01ed7e3799d` — reusable SFNT horizontal and vertical metrics parsers.
- `c8de95ac1908f13f908e8c4f581a3a00beee502b` — root horizontal metrics delegation.
- `9bbab6cba9ce0de8f412ede30cef9e8b81baaea0` — root vertical metrics delegation.
- `04e393f2859dbd8e79fcaefc43f46ffa1d93cc15` — Font parser regression tests (followed by a fixture-length correction).
- `22f74d996e30733d7bda5835b4df5bee804d889b` — exported CSS whitespace classifier.
- `6406497fcc175b5fedeb929f3958d274c08cc962` — root CSS classifier delegation.
- `5395b2e5f3899fe09c8cdc1bcd807dcbb166f9f6` — CSS classifier regression tests.
- Latest commit — corrected the vertical metrics fixture to the exact required `vmtx` size.

## Constraints

- Direct `main` branch only; retain root module and Go 1.23 target.
- Keep `css` and `font` independent from browser DOM and each other.
- Reuse existing test files; do not add test files.
- Ignore CI results. Do not use shell output redirection.

## Next local commands

```bash
gofmt -w css.go css/whitespace.go css_default_test.go font/metrics.go font_metrics.go font_vertical.go font_test.go
```

```bash
go test -p 1 . -run '^(TestCSSTrimWhitespaceUsesCSSWhitespaceOnly|TestCSSWhitespaceClassifierMatchesCSSSyntax|TestCSSComputedStylePackageOwnsValuesDefensively|TestCSSHTMLNodeAdapterExposesDOMNeutralTree|TestFontEngineParsesHorizontalAndVerticalMetrics|TestFontMetricsAliasesReusablePackageTypes|TestFontContainer.*)
```

```bash
go test -p 1 ./css ./font -count=1 -v -timeout=180s
```

## Next migration

- Font: extract cmap parsing and glyph lookup into a reusable package-owned cmap API.
- CSS: define reusable tokenizer token/value types, then move comment, string, escape, and component-value scanning behind those APIs.
- Preserve root browser-facing wrappers until dependent shaping, font selection, and cascade code have migrated.
 -count=1 -v -timeout=180s
```

```bash
go test -p 1 ./css ./font -count=1 -v -timeout=180s
```

## Next migration

- Font: extract cmap parsing and glyph lookup into a reusable package-owned cmap API.
- CSS: define reusable tokenizer token/value types, then move comment, string, escape, and component-value scanning behind those APIs.
- Preserve root browser-facing wrappers until dependent shaping, font selection, and cascade code have migrated.
