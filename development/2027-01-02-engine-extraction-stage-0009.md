# CSS / Font Engine Extraction — Stage 0009

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IN_PROGRESS — SFNT name-table parser moved; local validation pending.

## Delivered

### Font

- Added `font.ParseNames(table []byte) (FontNames, error)` in `font/name.go`.
- Moved name-table format 0/1 parsing and validation out of the browser-facing root package.
- Preserved UTF-16BE decoding and surrogate validation.
- Preserved format-1 BCP 47 language-tag parsing and locale preference behavior.
- Preserved Windows legacy East Asian code-page decoding and Macintosh script encodings.
- Preserved platform/encoding ranking, typographic IDs 16/17 preference, legacy IDs 1/2 fallback, PostScript name ID 6, and locale/platform pairing of family/subfamily.
- Root `FontNames` is now a type alias to `font.FontNames`; `FontContainer.Names` delegates to `font.ParseNames` and maps package error prefixes for compatibility.
- Added direct package coverage to existing `font_test.go`; no new test file was created.
- Removed parser-only imports from root `font.go`.

## Commits

- `1a03ea8ef47971b529595da480afdfb99adfb343` — extract SFNT name-table parser.
- `93a97eccc74c217865d8c06c579dcea89f3db3b3` — root compatibility facade.
- `4c34c9914d59745376d484c157bb653b80a8c93a` — remove parser-only root imports.
- `e2b3b2d1662c6d1c4511e77397e9961e3d4f590c` — direct package regression test.

## Constraints

- Direct `main` branch only; retain root module and Go 1.23 target.
- Keep `font` independent from browser DOM and `css`.
- Reuse existing test files; do not add test files.
- Ignore CI results. Do not use shell output redirection.

## Next local commands

```bash
gofmt -w font/name.go font.go font_test.go
```

```bash
go test -p 1 . -run '^(TestFontEngineParseNamesOwnsSFNTNameTable|TestFontContainerNames.*|TestFontNameLanguagePreference.*|TestFontContainer)$' -count=1 -v -timeout=180s
```

```bash
go test -p 1 ./font -count=1 -v -timeout=180s
```

## Next migration

- Font: continue extracting remaining standalone SFNT table parsers and define stable reusable face/instance APIs only after table ownership is established.
- CSS: establish package-owned tokenizer token/value structures before migrating scanner routines.
- Keep root compatibility wrappers while shaping, CSS font selection, and rendering consumers are migrated.
