# Stage 1334 — contain negative last-child margins inside a parent BFC

## Status

Regression coverage committed on `main`; local validation is pending.

## Purpose

Stage 1333 covers a positive last-child bottom margin inside a parent BFC. This stage adds the negative counterpart. A negative child margin can reduce the parent's auto height, but it must remain inside the parent's BFC and must not become the margin adjoining the following sibling.

## Coverage

`TestLayoutIndefinitePercentageMinHeightParentBFCContainsNegativeLastChildBottomMargin` covers parent BFC establishment through:

- `overflow: hidden`;
- `display: flow-root`.

The parent has unresolved `min-height: 50%` and its own `margin-bottom: 7px`. Its last child has 10px content height and `margin-bottom: -15px`, making the unconstrained auto-height contribution negative. The used content height is expected to clamp to zero. A following sibling has a positive 5px top margin.

The test asserts that:

- the parent's content height is zero after the negative auto-height contribution is clamped;
- the parent's bottom margin remains +7px;
- the following sibling starts after the parent's bottom edge and +7px margin, rather than being pulled upward by the child's -15px margin.

The regression is appended to the existing `layout_test.go`; no production code or new test file is introduced.

## Validation

- [x] Regression coverage committed.
- [x] Development plan updated.
- [ ] Run Stage 1329–1334 focused tests and adjacent BFC/margin-strut regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual results.
- CI results are intentionally ignored per project instruction.
