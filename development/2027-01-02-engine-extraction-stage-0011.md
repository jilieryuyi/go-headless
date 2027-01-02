# Engine extraction stage 0011 — CSS computed-value primitives

Date: 2027-01-02

## Changes

- Moved the supported initial CSS property-value catalog into `css.InitialValues`.
- Moved inherited-property classification into `css.IsInheritedProperty`, including CSS custom-property inheritance and case normalization for ordinary property names.
- Updated the root CSS cascade implementation to delegate to the reusable package while retaining its internal compatibility wrapper.
- No new test files were added in this stage.

## Boundaries

- This extracts reusable computed-value policy, not the browser's full cascade engine.
- Selector matching, stylesheet collection, media evaluation, URL resolution, and HTML tree traversal remain in the root package and must be separated behind the existing `css.Node` adapter before CSS extraction can be declared complete.
- Font SFNT directory, cmap, names, metrics, kerning, and VORG parsing are already represented in `font`; stateful OpenType shaping/variation/outline/raster code remains to be audited for browser-independent dependencies.

## Validation

Run the CSS and font package tests plus the root package regression tests after formatting. CI results are intentionally ignored; local test feedback is authoritative.
