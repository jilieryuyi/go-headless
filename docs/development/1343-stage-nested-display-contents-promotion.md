# Stage 1343 — recursively flatten nested display: contents wrappers without losing promoted sibling order

## Goal

Verify that recursive `display: contents` flattening preserves the document order and layout-box association of multiple promoted empty block siblings, even when wrappers are nested at several DOM depths.

## Coverage

The parent establishes a `flow-root` BFC. Three empty block siblings are promoted through nested `display: contents` wrappers:

- First: top +30px, bottom -12px.
- Second: top +18px, bottom -20px.
- Third: top +11px, bottom -4px.

The aggregate adjoining strut retains the maximum positive (+30px) and minimum negative (-20px) extrema, yielding 10px of parent content height. The test verifies three promoted child boxes in DOM order, the parent's own +7px bottom margin, and the following sibling's position.

## Implementation

- Added `TestLayoutParentBFCContainsPromotedEmptySiblingsThroughNestedDisplayContents` to `layout_test.go`.
- No production code changes and no new test file.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1343.

## Validation

- [ ] Run Stage 1338–1343 focused tests and adjacent nested display-contents/empty-sibling margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- CI results are intentionally ignored per project instruction.
