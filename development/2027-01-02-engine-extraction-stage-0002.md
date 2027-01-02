# CSS / Font Engine Extraction — Stage 0002

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IN_PROGRESS — reusable ComputedStyle moved; local validation pending.

## Delivered

- Added `css.ComputedStyle` and `css.NewComputedStyle` in `css/computed.go`.
- Moved ordinary property normalization, case-sensitive custom-property lookup, and defensive property-map copying into the CSS package.
- Replaced the root package's concrete `ComputedStyle` with a compatibility type alias.
- Updated `Document.ComputedStyle` to construct the reusable CSS type.
- Added regression coverage to the existing `css_default_test.go`; no test file added.

## Commits

- `a9361889981a92f2bc7cc88bdce74ed4461f5c7b` — reusable CSS ComputedStyle.
- `e7195fc95b4ae654d84c45fa18934d7c13ef3db1` — root compatibility alias and constructor.
- `39e737556c7281aee569800d6f5bffca8f596d1a` — direct regression test.

## Constraints

- Direct `main` branch work only.
- Preserve the root module and Go 1.23 compatibility.
- Keep `css` independent of browser DOM and `font`.
- Add tests to existing files; ignore CI results.

## Next local commands

```bash
gofmt -w css.go css_default_test.go css/computed.go
```

```bash
go test -p 1 . -run '^(TestCSSComputedStylePackageOwnsValuesDefensively|TestCSSHTMLNodeAdapterExposesDOMNeutralTree|TestCSSDefault.*)$' -count=1 -v -timeout=180s
```

```bash
go test -p 1 ./css -count=1 -v -timeout=180s
```

## Next migration

Continue extracting CSS declaration/tokenizer/parser primitives with no DOM dependency, then migrate selector matching to consume the `css.Node` adapter. Continue Font extraction from table/container and name/metrics APIs into `/font`, preserving root aliases.
