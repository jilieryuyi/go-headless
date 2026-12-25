# Browser MVP P0 — Initial display-list foundation

**Status:** implementation committed; local Go validation pending.

## Scope delivered

- Added exported `DisplayList`, `PaintCommand`, and `PaintCommandKind` types.
- Added `Document.DisplayList(viewportWidth, viewportHeight)` to build the intermediate representation from the existing block-flow layout tree.
- Added `Page.DisplayList()` using the page's configured viewport and the page JavaScript/document mutex for a consistent page-owned snapshot.
- Emitted element padding-box backgrounds, then clockwise border strips, then descendants in layout/DOM order.
- Kept the command geometry in CSS pixels and retained color/border-style tokens as metadata for a future raster backend.
- Added tests for nested parent-before-child order, background/border geometry, hidden-subtree exclusion, invalid viewport rejection, and Page viewport configuration.

## Explicit limitations

- This is an inspectable display-list intermediate representation, not a rasterizer.
- Text and inline formatting, images/replaced elements, SVG, clipping, opacity, transforms, stacking contexts, PNG/JPEG encoding, and screenshot APIs are not implemented.
- The current CSS cascade expands border shorthands to width longhands only. For this initial paint subset, positive border widths are represented as solid edges using computed `color` unless supported border longhands provide more detail. This is not full CSS border-style/color conformance.

## Validation

The test file `display_list_test.go` was added, but neither focused nor full Go tests were executed in this GitHub editing session. Validation remains pending. Run locally:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

Do not mark this increment validated until the commands pass on the exact commit under test.

## Next increment

Proceed to P1: define text-run, line-box, and glyph-position contracts, then implement a bounded inline formatting/measurement path. Do not add unrelated CSS edge-case coverage unless a representative MVP fixture requires it.
