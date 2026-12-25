# Stage 1539 — parent BFC contains nested overflow:clip through-struts

## Goal

Verify that `overflow: clip` can merge an empty descendant's positive/negative margins through its own edges without allowing that internal through-strut to escape an ancestor BFC.

## Regression coverage

Added `TestLayoutParentBFCContainsNestedOverflowClipThroughStrut` to the existing `layout_test.go`.

- Parent establishes `flow-root` and has authored outer margins of +11px/+13px.
- Nested `overflow: clip` has an empty child with +30px/-20px margins.
- Confirms the nested clip's internal through-strut remains (+30px,-20px).
- Confirms the parent BFC external top/bottom struts remain (+11px,0)/(+13px,0).
- Checks the following sibling position to ensure the nested through-strut does not escape the parent BFC.
- No production code change and no new test file.

## Status

- [x] Add grouped regression coverage.
- [x] Keep layout tests grouped in `layout_test.go`.
- [x] Commit directly to `main`.
- [ ] Run focused local test.
- [ ] Run full local Go test suite.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutParentBFCContainsNestedOverflowClipThroughStrut$' -count=1 -v
go test ./... -run '^(TestLayoutParentBFCContainsNestedOverflowClipThroughStrut|TestLayoutOverflowClipEmptyDescendantMarginStrutCollapsesThrough)$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```

Test commit: `7a1d035b23baa34bf19daf87bf1b3b0951fd8b3d`.
