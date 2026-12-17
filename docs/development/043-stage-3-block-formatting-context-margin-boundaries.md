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
- `TestLayoutBlockFormattingContextDescendantMarginsDoNotEscapeEmptyAncestor`: verifies a BFC descendant is not treated as an empty collapsible-through chain and that its internal margins contribute to ancestor content height.

A follow-up review tightened the empty-subtree predicate: an ancestor containing a BFC descendant is not itself an empty margin-collapsible chain. The BFC root's own margins may still collapse with external siblings, but descendant margins stay in its internal content flow.

## Verification

- BFC detection commit: `a356eb29832537b2d0522b1d3065631a51356cda`.
- Child-edge guard commit: `a4e87aa4833d8c5ab37f0c6434537cb1b9a982ad`.
- Regression test commit: `0890a719d28026235c854714e2d838b02dc4893e`.
- BFC descendant flow correction: `9e0f63e72966d547d1e13b5f426f95fa3f4754ec`.
- Strengthened regression assertion: `3683a5e051f9b1de3060630e18d32680306f1b7a`.
- CI exposed an incorrect expected parent content height in the BFC fixture: both child top and bottom margins are contained, so the correct content height is 80px and the following sibling begins at 105px. Corrected fixture commit: `1388b7c0044d26eb1d12c358566ab42522713d7b`.
- Exact-head CI status must be checked before accepting this stage. Required checks are `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, Windows, and macOS.
- No local Go test execution is claimed.

## Follow-up

Add BFC boundary cases for parent top/bottom margins with mixed positive and negative values, then document unsupported float/clearance interactions explicitly.


## Stage 044 follow-up

The exact-head CI run [50184500208](https://github.com/jilieryuyi/go-headless/actions/runs/50184500208) found that a BFC root with an in-flow block child was still normalized as an empty-through subtree, dropping the BFC root's internal content height. Stage 044 changes the empty-subtree predicate so an in-flow child keeps the BFC root's contained flow height. The same run also confirmed the preceding sibling fixture's correct following position is 105px (parent content origin 10px + 80px content height + 15px collapsed bottom margin), not 110px. The descendant fixture retains 40px: the empty child's own 30px/40px margins self-collapse to 40px inside the BFC.
