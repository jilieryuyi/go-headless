# Stage 1346 — negative margin boundaries for inline list-item flow-root permutations

## Goal

Verify that every accepted three-keyword inline flow-root list-item ordering preserves independent negative block-sibling margins, including when the atomic inline box is promoted through nested `display: contents` wrappers.

## Coverage

Expanded the existing `TestLayoutModernInlineFlowRootPreservesNegativeSiblingMarginsAsSeparate` table from the two non-list-item keyword orders to all eight accepted forms:

- `inline flow-root` and `flow-root inline`
- `inline flow-root list-item`
- `inline list-item flow-root`
- `flow-root inline list-item`
- `flow-root list-item inline`
- `list-item inline flow-root`
- `list-item flow-root inline`

Each form runs both direct and nested-`display: contents` cases. The fixture verifies that the preceding block's -12px bottom margin and the inline atomic box's -18px top margin remain separate (-30px total), and that the atomic box's -15px bottom margin and following block's -25px top margin remain separate (-40px total). It also verifies that the atomic box retains its 10px child layout.

## Implementation

- Extended the existing grouped regression in `layout_test.go`.
- No production code change and no new test file.

## Validation

- [ ] Run `go test ./... -run '^TestLayoutModernInlineFlowRootPreservesNegativeSiblingMarginsAsSeparate$' -count=1 -v`.
- [ ] Run adjacent inline-flow-root/list-item and display-contents regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- **Current status:** Test matrix implementation committed; local execution pending. Do not mark validated until user-local output confirms the matrix.
- CI results are intentionally ignored per project instruction.
