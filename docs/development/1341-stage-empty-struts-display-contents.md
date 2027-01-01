# Stage 1341 — preserve empty-block margin struts through display: contents

## Goal

Ensure a `display: contents` wrapper does not introduce a box boundary or break the adjoining margin chain formed by nested empty block descendants. Promoted descendants must still be included in the ancestor BFC's contained margin strut.

## Coverage

The test uses a three-level empty block chain with signed margins:

- Outer: top +30px, bottom -12px.
- Middle: top +18px, bottom -8px.
- Inner: top +25px, bottom -20px.

The extrema collapse to +10px. Two subtests place the `display: contents` wrapper at different DOM depths: between outer and middle, and between middle and inner. Each verifies the parent `flow-root` content height, its own +7px bottom margin, and the following sibling's position.

## Implementation

- Added `TestLayoutParentBFCContainsEmptyBlockStrutThroughDisplayContents` to `layout_test.go`.
- No production code changes and no new test file.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1341.

## Validation

- [ ] Run Stage 1338–1341 focused tests and adjacent display-contents/BFC margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- CI results are intentionally ignored per project instruction.
