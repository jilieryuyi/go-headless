# Engine extraction Stage 0001 — CSS and Font package boundaries

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IN_PROGRESS — dependency inventory and package contracts recorded; source extraction not yet complete.

## User direction

Extract CSS into `/css` and font-related functionality into `/font` before continuing subsequent feature development. Both should become reusable engines, with future reuse from go-svg.

## Initial inventory

- Root module: `github.com/jilieryuyi/go-headless`, Go 1.23.0.
- CSS implementation: root `css.go`, approximately 8,234 lines / 231 KB, currently imports `internal/html5`.
- CSS directly uses HTML node type, data, namespace, attributes, parent, child, and sibling fields. A DOM-neutral adapter is a prerequisite for extraction.
- Existing CSS public declarations include `ComputedStyle`, `ParseInlineStyle`, `CSSNumber`, `CSSFontFaceSource`, and `CSSFontFace`; stylesheet parsing currently exposes an internal processor method. Public API compatibility must be designed before moving implementation.
- Font implementation spans `font.go`, `font_composite.go`, `font_gpos.go`, `font_gvar.go`, `font_horizontal.go`, `font_hvar.go`, `font_layout.go`, `font_metrics.go`, `font_mvar.go`, `font_outline.go`, `font_raster.go`, `font_shaper.go`, `font_variations.go`, `font_vertical.go`, and `font_vvar.go`.
- `font_raster.go` mixes reusable SFNT shaping/rasterization/font matching with CSS font-style and browser render-configuration integration. It cannot be moved as one file without creating reverse dependencies.
- Existing CSS and font tests are already consolidated across root test files. Keep this policy during migration.
- Keep a single Go module initially; no nested modules or Go-version increase.

## Target package contracts

- `/css`: parser, selectors, stylesheet model, cascade, computed values, media/supports, and font-face descriptors. It consumes a DOM-neutral adapter and never imports `internal/html5` or root `go-headless`.
- `/font`: SFNT/OpenType parsing, cmap/names/metrics, GDEF/GSUB/GPOS, variations, shaping, outlines, and reusable rasterization. It never imports root `go-headless` or `css`.
- Root package: HTML DOM adapter, page/resource loading, CSS-to-font wiring, browser font registration/render configuration, and compatibility adapters.
- Future go-svg integration consumes the stable package APIs; its current font interfaces must remain source-compatible.

## Stage sequence

1. Define the CSS DOM adapter contract and extract independent CSS primitives.
2. Move CSS parser/selector/cascade/computed-style/media/font-face behavior and adapt the HTML DOM.
3. Separate reusable font engine logic from CSS/browser-specific integration.
4. Move Font engine implementation and add root compatibility adapters.
5. Verify independent builds, root tests, public API docs and Go 1.23 compatibility.
6. Resume ordinary feature work and integrate go-svg.

## Validation evidence

- Current root `debug.log` blob SHA `f3ae00da9f73c8dc2b5c24444427e5b006b46809` validates only the earlier UTF-16 surrogate stage.
- It does not include the Macintosh Greek regression committed in Stage 4632. Stage 4632 remains IN_PROGRESS pending a matching local run.
- Ignore CI results. Do not infer test success from stale logs or a command that ran no tests.

## Next work

Implement the CSS DOM adapter contract first, then move a first self-contained CSS primitive/API slice into `/css`. Preserve the existing root API while the migration is incremental.
