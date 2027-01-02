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

- The independent `css` package already owns `CSSNumber`, `TrimWhitespace`, and `ComputedStyle`; the root `CSSNumber` remains a compatibility delegate.
- This stage deliberately did not move declaration parsing or tokenization yet: those routines share substantial selector/stylesheet internal state, so the next extraction should establish explicit package-owned token and declaration types rather than copy implementation fragments.

## Commits

- `122dedd8b252dee925344788852bf01ed7e3799d` — reusable SFNT horizontal and vertical metrics parsers.
- `c8de95ac1908f13f908e8c4f581a3a00beee502b` — root horizontal metrics delegation.
- `9bbab6cba9ce0de8f412ede30cef9e8b81baaea0` — root vertical metrics delegation.
- Latest commit — tests for both parser APIs in existing `font_test.go`.

## Constraints

- Direct `main` branch only; retain root module and Go 1.23 target.
- Keep `css` and `font` independent from browser DOM and each other.
- Reuse existing test files; do not add test files.
- Ignore CI results. Do not use shell output redirection.

## Next local commands

```bash
gofmt -w font/metrics.go font_metrics.go font_vertical.go font_test.go
```

```bash
go test -p 1 . -run '^(TestFontEngineParsesHorizontalAndVerticalMetrics|TestFontMetricsAliasesReusablePackageTypes|TestFontContainer.*)$' -count=1 -v -timeout=180s
```

```bash
go test -p 1 ./css ./font -count=1 -v -timeout=180s
```

## Next migration

- Font: extract cmap parsing and glyph lookup into a reusable package-owned cmap API.
- CSS: define reusable tokenizer token/value types, then move comment, string, escape, and component-value scanning behind those APIs.
- Preserve root browser-facing wrappers until dependent shaping, font selection, and cascade code have migrated.
