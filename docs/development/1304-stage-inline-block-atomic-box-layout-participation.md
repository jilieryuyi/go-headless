# Stage 1304 — inline-block atomic box layout participation

## Problem

The Stage 1302 regression uses a nested wrapper with `display: inline-block; width: 100%`. The layout result contained the outer and middle boxes, but the article wrapper had zero height and no descendants. The test consequently failed while locating its expected fixture boxes, before reaching the percentage-height assertions.

## Root cause

The layout engine currently omits inline formatting geometry. Its shared `isInlineLevelDisplay` predicate therefore caused `inline-block` elements to be discarded at every block-flow traversal point. Unlike ordinary inline content, however, an inline-block is an atomic box that establishes an independent block formatting context. Its explicit width and auto content height are representable by the existing block layout path.

## Change

- Added `isAtomicInlineBlockDisplay` to distinguish the supported inline-block box from inline content whose geometry remains unsupported.
- Allow inline-block boxes through document-root layout, descendant layout, and first/last in-flow block-child discovery.
- Keep the inline-block BFC boundary intact through the existing `displayEstablishesBlockFormattingContext` logic.
- Keep other inline-level display values excluded from block geometry.
- Reuse the existing Stage 1302 regression in `layout_test.go`; no new test file was added.

## Validation

- [ ] Run `go test ./... -run 'TestLayoutNestedBFC(InlineBlock|Float)AutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [ ] Run `go vet ./...`.
- CI results are intentionally ignored by project instruction. Record local command output before marking validation complete.
