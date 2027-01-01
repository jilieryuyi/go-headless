# Stage 035 — Empty-block sibling margin collapsing

## Scope

Implement the first bounded Stage 3 margin-collapse case: an empty in-flow block with no non-whitespace text, in-flow element children, vertical padding, or vertical border collapses its top and bottom margins through to adjacent in-flow block siblings.

Parent/child edge collapsing and BFC boundaries are intentionally excluded.

## Implementation

- Added `advanceBlockFlow` to maintain the pending vertical margin strut and block cursor.
- Added `isEmptyBlockForMarginCollapse` to restrict the behavior to the explicitly supported empty-block shape. Non-whitespace text, visible element children, vertical padding, and vertical borders prevent this collapse path.
- Reused the existing positive-plus-negative margin collapse rule so positive, negative, and mixed margin chains share one calculation.
- Updated both root-level and nested block-flow loops to use the same cursor advancement helper.
- Added positive, negative, and mixed margin fixtures for an empty block between siblings, plus negative coverage for padding/content boundaries.
- All layout tests remain consolidated in `layout_test.go`.

## Changed files

- `layout.go`
- `layout_test.go`

## Verification

- Initial exact-commit run [50181187619](https://github.com/jilieryuyi/go-headless/actions/runs/50181187619) exposed a mixed-margin chain defect: pairwise summation discarded the independent maximum-positive and minimum-negative components. Its Ubuntu test failed as expected; vet was skipped.
- Corrected the algorithm by preserving a margin strut with separate positive and negative extrema across the full empty-block chain.
- Current exact commit under verification: `b0fa283b6d4567250f1169f8b389562a0cf80eed`.
- GitHub Actions run [50181314705](https://github.com/jilieryuyi/go-headless/actions/runs/50181314705): Ubuntu and Windows `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` have passed. macOS remains queued. No local Go test execution is claimed.

## Limitations

This increment covers an empty block between sibling blocks only. It does not implement parent/first-child or parent/last-child margin collapse, empty-block collapse through arbitrary nested structures, BFC boundaries, floats, or full CSS 2.2 layout behavior.
