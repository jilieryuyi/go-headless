# Stage 1313 — inline outer display boundaries in empty-block analysis

## Goal

Keep empty-block margin-strut analysis consistent with the CSS Display outer-type classifier. Inline outer display values are inline-content boundaries even when their inner formatting type is ordinary flow and they do not establish a BFC.

## Changes

- Replaced the narrow `inline` / `inline-block` checks in `emptyBlockSubtree` with `isInlineLevelDisplay`.
- Extended the existing grouped parent-edge margin regression matrix with `inline flow` and reversed `flow inline` cases on both leading and trailing edges.
- Kept all coverage in `layout_test.go`; no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutInlineContentBlocksParentEdgeMarginCollapse|TestLayoutInlineContentSeparatesBlockSiblingMargins|TestLayoutEmptyBlock|TestLayoutNestedEmptyBlock' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
