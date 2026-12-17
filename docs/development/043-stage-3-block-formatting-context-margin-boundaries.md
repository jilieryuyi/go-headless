# Stage 043 — Block formatting context margin boundaries

## Scope

Introduce conservative BFC detection for the supported layout subset and prevent parent/child margin collapse from crossing a BFC boundary.

Supported BFC triggers in this stage:
- `display: flow-root`.
- `overflow: hidden`, `auto`, `scroll`, or legacy `overlay` on the formatting-context root.

This is not a full overflow, float, or clearance implementation.

## Implementation

- Add `establishesBlockFormattingContext` for the supported triggers.
- Disable parent/first-child and parent/last-child margin collapse when either relevant edge belongs to a BFC root.
- Keep a BFC root's own margins eligible to collapse with adjacent siblings, while preventing descendant margins from being added to its outgoing empty-subtree strut.
- Preserve local parent-child top-edge accounting in `advanceBlockFlow`.

## Regression coverage

Added to `layout_test.go`:
- `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse`: overflow hidden, overflow auto, and display flow-root; verifies child top/bottom margins remain inside the BFC root.
- `TestLayoutBlockFormattingContextDescendantMarginsDoNotEscapeEmptyAncestor`: verifies descendant margins do not escape through an empty ancestor wrapping a BFC root.

## Verification

- BFC detection commit: `a356eb29832537b2d0522b1d3065631a51356cda`.
- Child-edge guard commit: `a4e87aa4833d8c5ab37f0c6434537cb1b9a982ad`.
- Regression test commit: `0890a719d28026235c854714e2d838b02dc4893e`.
- Exact-head CI status must be checked before accepting this stage. Required checks are `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, Windows, and macOS.
- No local Go test execution is claimed.

## Follow-up

Add BFC boundary cases for parent top/bottom margins with mixed positive and negative values, then document unsupported float/clearance interactions explicitly.
