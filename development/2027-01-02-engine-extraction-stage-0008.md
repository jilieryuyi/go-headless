# CSS / Font Engine Extraction — Stage 0008

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IN_PROGRESS — legacy kern format-0 parser moved; local validation pending.

## Delivered

### Font

- Added the reusable `font.Kerning(kern []byte, left, right, glyphCount uint16)` API.
- Moved legacy SFNT `kern` table validation and format-0 horizontal pair lookup into `font/kerning.go`.
- Preserved the supported-subtable policy: horizontal, non-cross-stream, non-minimum format 0 only.
- Preserved pair-array ordering and glyph-range validation, format-0 search parameter validation, binary search, additive subtables, and override subtables.
- Empty/missing kern data returns zero adjustment; glyph IDs are still validated against the supplied glyph count.
- Root `FontContainer.Kerning` remains source-compatible and delegates to the new package API after reading font metrics and the optional `kern` table.
- Added direct package API coverage to the existing `font_test.go`; no new test file was created.
- Removed now-unused imports from root `font_metrics.go`.

## Commits

- `36e7409e5e9ccd7782f47a1059229aaa417206f8` — extract legacy kern format-0 parser.
- `923517efe505902f13c4dc7a61fa78bf60e55980` — delegate root kerning lookup.
- `2adcb52ae7c3e1649eb7f973bfe8deb2da1f2120` — add direct package regression test.
- `7fc606586050968b94807f9c5eb9433654125f36` — remove unused root imports.
- `7279f3b2a23714170ff224eb99ba101ef6bc147f` — correct format-0 pair fixture offsets.

## Constraints

- Direct `main` branch only; retain root module and Go 1.23 target.
- Keep `font` independent from browser DOM and `css`.
- Reuse existing test files; do not add test files.
- Ignore CI results. Do not use shell output redirection.

## Next local commands

```bash
gofmt -w font/kerning.go font_metrics.go font_test.go
```

```bash
go test -p 1 . -run '^(TestFontEngineKerningOwnsLegacyFormatZeroLookup|TestFontLegacyKerning.*|TestFontContainer.*)$' -count=1 -v -timeout=180s
```

```bash
go test -p 1 ./font -count=1 -v -timeout=180s
```

## Next migration

- Font: extract SFNT name-table parsing and its language/encoding selection behind a reusable package API. Preserve the existing root `FontNames` type as a compatibility facade or alias.
- CSS: establish package-owned tokenizer token/value structures before migrating scanner routines.
- Keep root compatibility wrappers while shaping, CSS font selection, and rendering consumers are migrated.
