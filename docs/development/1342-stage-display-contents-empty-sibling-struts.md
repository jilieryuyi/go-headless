# Stage 1342 — preserve promoted empty-sibling margin struts through display: contents

## Goal

Extend `display: contents` margin-collapse coverage from one promoted descendant chain to multiple promoted empty block siblings. The wrapper must generate no box, while its visible descendants participate in the same sibling margin-collapse sequence inside the ancestor BFC.

## Coverage

The parent establishes a `flow-root` BFC and contains a `display: contents` wrapper with two empty block siblings:

- First sibling: top +30px, bottom -12px.
- Second sibling: top +18px, bottom -20px.

The adjoining sibling strut preserves +30px and -20px extrema, producing a 10px parent content height. A second variant inserts whitespace, a comment, and a `display: none` subtree with deliberately large margins; none should generate a box or affect the visible sibling strut.

Both variants assert that exactly two child boxes are promoted, the parent's own +7px bottom margin is preserved, and the following sibling starts after the parent BFC boundary.

## Implementation

- Added `TestLayoutParentBFCContainsPromotedEmptySiblingStrutThroughDisplayContents` to `layout_test.go`.
- No production code changes and no new test file.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1342.

## Validation

- [ ] Run Stage 1338–1342 focused tests and adjacent display-contents/empty-sibling/BFC margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- CI results are intentionally ignored per project instruction.
