# Stage 1336 — contain nested empty-block signed margin struts inside a parent BFC

## Status

Regression coverage committed on `main`; local validation is pending.

## Purpose

Stage 1335 covers one empty child whose own top and bottom margins collapse. This stage extends that boundary through a nested chain of two empty ordinary blocks. The margins from both levels should collapse into one signed strut. Because the containing parent establishes a BFC, the resulting strut contributes to the parent's content height and must not escape through its outer bottom edge.

## Coverage

`TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut` uses a parent with unresolved `min-height: 50%`, `margin-bottom: 7px`, and `display: flow-root`. Two nested empty blocks contribute margins:

- Mixed signs: +20px, -10px, -5px, +15px collapse to +10px.
- All positive: +10px, +20px, +5px, +30px collapse to +30px.
- All negative: -20px, -10px, -5px, -15px collapse to -20px; the parent's used content height is clamped to zero.

Each case checks the parent's content height, the unchanged +7px parent bottom margin, and the following sibling's position after the parent BFC boundary.

The regression is appended to the existing `layout_test.go`; no production code or new test file is introduced.

## Validation

- [x] Regression coverage committed.
- [x] Development plan updated.
- [ ] Run Stage 1329–1336 focused tests and adjacent nested-empty-block/BFC margin-strut regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual results.
- CI results are intentionally ignored per project instruction.
