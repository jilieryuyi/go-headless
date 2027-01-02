# Reusable CSS and Font engine extraction plan

**Priority:** This work must finish before ordinary feature development resumes.  
**Branch:** `main`  
**Module baseline:** Go 1.23.0; keep the existing single root module during extraction.

## Target dependency graph

```text
go-headless browser/root
  ├── css
  └── font

go-svg (future consumer)
  ├── css
  └── font
```

The `css` and `font` packages must not import the root `go-headless` package. CSS must not depend on `internal/html5`; the browser supplies an adapter implementing the CSS DOM contract. Font must not depend on CSS or browser rendering types.

## Package responsibilities

### `github.com/jilieryuyi/go-headless/css`

- CSS tokenization and parsing.
- Initial property values and inherited-property classification (now owned by the reusable CSS engine).
- Stylesheet/rule representation, imports, namespaces, media and supports conditions.
- Selector parsing and matching.
- Cascade, inheritance, custom properties and computed values.
- CSS font-face descriptors, including family/style/weight/stretch/unicode-range/src metadata.
- A DOM-neutral node/attribute adapter contract. HTML DOM and SVG DOM can each implement it.
- Reusable @font-face source and descriptor data contracts; browser stylesheet parsing remains an adapter until the parser is extracted.

### `github.com/jilieryuyi/go-headless/font`

- SFNT container and table validation, names, cmap and metrics.
- OpenType GDEF, GSUB and GPOS parsing/execution.
- Variation axes and variation tables (avar/gvar/HVAR/VVAR/MVAR).
- Text shaping, glyph outlines and reusable rasterization.
- Font-face metadata and selection primitives that do not require CSS or browser state.
- Standalone OpenType table decoders, including VORG vertical-origin lookup.

### Root browser adapters

- HTML DOM adapter and page/document integration.
- Stylesheet fetching, resource lifecycle and URL resolution.
- Mapping computed CSS font properties and @font-face descriptors to font registrations.
- Browser render configuration, paint/display-list integration and compatibility wrappers for existing root APIs.

## Migration rules

1. Move behavior without redesigning algorithms; preserve current semantics and errors.
2. Keep existing public root APIs working through adapters/wrappers where practical.
3. Do not create nested go.mod files in this phase.
4. Keep the Go 1.23.0 baseline.
5. Reuse existing CSS/font test files; avoid increasing test-file count.
6. Work directly on main; ignore CI results.
7. Every implementation stage records focused local test commands. Inspect all root `debug*.log` files and only accept evidence that runs the intended tests against the matching source commit.
8. Do not use shell output redirection.

## Execution stages

1. CSS DOM adapter contract and independent CSS primitives.
2. CSS parser, selector, cascade, computed-style, media/supports and font-face extraction; root HTML adapter and compatibility surface. The @font-face descriptor contracts now live in `css`. The modeled initial-property values and inherited-property rules also live in `css`; the root package retains a compatibility lookup wrapper.
3. Font dependency inventory and separation of reusable engine logic from CSS/browser integration.
4. Font SFNT/OpenType, metrics, variation, shaping, outline and rasterization extraction; root compatibility adapters. Continue moving standalone table decoders before moving the stateful shaping/raster pipeline.
5. Package independence, root integration, documentation and Go 1.23 verification.
6. Resume feature development; then integrate the stable packages into go-svg without breaking its existing font interfaces.

## Acceptance

Both import paths `github.com/jilieryuyi/go-headless/css` and `github.com/jilieryuyi/go-headless/font` compile independently, have documented reusable APIs, and do not import the root browser package. Existing browser behavior remains covered by local tests. Only after this point may ordinary feature work resume.


## 2027-01-02 continuation

- Moved the supported CSS initial-value catalog and inherited-property classification into `css`.
- Root CSS cascade code now delegates these rules to the package and retains only its compatibility-facing internal wrapper.
- This remains an incremental extraction: the selector/cascade/parser implementation is still browser-coupled and is not yet fully independent. Do not mark CSS extraction complete until those dependencies have been removed and package-level tests cover the public engine API.


## Test migration and root cleanup policy

- New tests for package-owned CSS primitives live in `css`; new tests for package-owned SFNT/VORG primitives live in `font`.
- Existing root `css*_test.go` suites exercise browser integration, HTML selector matching, stylesheet loading, form states, media/layout interaction, and root-private helpers. They remain root integration tests until those features are moved behind the CSS node/resource interfaces.
- Existing root `font*_test.go` suites exercise `FontContainer`, `SFNTShaper`, variation/outline/raster integration, and root-private glyph helpers. They remain root integration tests until the full engine and its public API are moved.
- Root implementation files must only be deleted after their implementation and corresponding unit tests have moved and repository-wide references are eliminated. Deleting them earlier would remove active browser-facing behavior rather than complete extraction.
- Completion requires package tests to cover the extracted public behavior, root integration tests to cover adapters, and no duplicate root-owned engine implementation.


## 2027-01-02 continuation — horizontal metrics

- Extracted the pure hhea/hmtx glyph-metric decoder into `font.GlyphHorizontalMetrics`.
- The root `FontContainer` remains responsible for table ownership, glyph-location validation, and TrueType composite `USE_MY_METRICS` resolution, then delegates the table-level decode to `font`.
- Added package tests for long-metric and trailing-bearing lookup, malformed hmtx, and reserved hhea fields.
- This is a deliberate split between a reusable table decoder and the browser/container adapter; the root file cannot be deleted until the remaining composite-outline dependency is moved or exposed through an appropriate font package API.
