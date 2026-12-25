# Stage 1547 — multiple empty overflow:clip children through nested display:contents

## Goal

Verify that first/last empty block margins are independently propagated to an `overflow: clip` box when its children are promoted through several nested `display: contents` wrappers, while interior sibling margins and hidden descendants remain internal.

## Changes

- Added `TestLayoutOverflowClipMultipleEmptyChildrenAcrossNestedDisplayContents` to the existing `layout_test.go`; no new test file.
- The clip contains a first empty block, a large-margin `display:none` block, and a last empty block nested under multiple `display: contents` wrappers.
- Checks exact flattened DOM-to-layout identity for both visible descendants.
- Checks clip top edge `(+5px, -11px)`, bottom edge `(+6px, -23px)`, and combined through-strut `(+6px, -23px)`; the large interior margins `+100px/+90px` must not escape.
- Checks that the ancestor `display: flow-root` BFC keeps both outer edge struts at `(0,0)`.

## Status

Implemented; focused and full local validation pending. CI is intentionally ignored per project instructions.

## Commits

- Test: `b378cd3e992286c758870319299288b11580d4b1`
