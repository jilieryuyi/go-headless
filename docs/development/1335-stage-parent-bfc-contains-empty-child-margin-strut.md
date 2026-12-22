# Stage 1335 — contain empty-child signed margin struts inside a parent BFC

## Status

Regression coverage committed on `main`; local validation is pending.

## Purpose

Stages 1333–1334 cover positive and negative bottom margins on non-empty last children. This stage covers an empty ordinary child. Its own top and bottom margins collapse together, producing one signed margin strut. Because the parent establishes a BFC, that resulting strut contributes to the parent's content flow and must not escape through the parent's outer bottom edge.

## Coverage

`TestLayoutParentBFCContainsEmptyChildSignedMarginStrut` covers parent BFC establishment through:

- `overflow: hidden`;
- `display: flow-root`.

Cases include:

- mixed-sign margins (+20px and -10px), whose collapsed strut is +10px;
- all-negative margins (-20px and -10px), whose negative auto-height contribution is clamped to zero by the unresolved percentage `min-height`;
- all-positive margins (+20px and +10px), whose collapsed strut is +20px.

Each case verifies the parent's content height, its unchanged +7px bottom margin, and the following sibling's position after the parent BFC boundary.

The regression is appended to the existing `layout_test.go`; no production code or new test file is introduced.

## Validation

- [x] Regression coverage committed.
- [x] Development plan updated.
- [ ] Run Stage 1329–1335 focused tests and adjacent empty-block/BFC margin-strut regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual results.
- CI results are intentionally ignored per project instruction.
