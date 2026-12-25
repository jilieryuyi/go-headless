# Stage 1333 — contain last-child margins when the parent establishes a BFC

## Status

Regression coverage committed on `main`; local validation is pending.

## Purpose

Stage 1332 verifies that a last child establishing its own BFC contains its bottom margin. This stage covers the other side of the boundary: the parent itself establishes a BFC. In that case, the last child's margin must contribute to the parent's auto height rather than collapse through the parent.

## Coverage

`TestLayoutIndefinitePercentageMinHeightParentBFCContainsLastChildBottomMargin` covers parent BFC establishment through:

- `overflow: hidden`;
- `display: flow-root`.

The parent has unresolved `min-height: 50%` and its own `margin-bottom: 7px`. Its normal-flow child has 10px content height and a positive 15px bottom margin. The following sibling has a 5px top margin.

The test asserts a 25px parent content height (10px child content plus its contained 15px bottom margin), an unchanged +7px parent bottom margin, and the following sibling position after that parent margin. This distinguishes parent BFC containment from ordinary parent/last-child margin collapse.

The regression is appended to the existing `layout_test.go`; no production code or new test file is introduced.

## Validation

- [x] Regression coverage committed.
- [x] Development plan updated.
- [ ] Run Stage 1329–1333 focused tests and adjacent BFC/margin-strut regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual results.
- CI results are intentionally ignored per project instruction.
