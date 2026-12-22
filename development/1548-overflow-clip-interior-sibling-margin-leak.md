# Stage 1548 — exclude interior sibling margins from multiple-child overflow:clip bottom edges

## Failure

The existing regression `TestLayoutOverflowClipMultipleEmptyChildrenKeepInteriorMarginsInternal` exposed that the combined clip through-strut could retain the large positive margin from an interior sibling boundary. The reconstructed last-child edge was being unioned with `LayoutBox.bottomMarginStrut`, which had already accumulated internal sibling extrema during layout.

## Root cause

For an `overflow: clip` box with multiple in-flow children, the first child's top edge and last child's bottom edge are the only descendant edges adjoining the clip's outer edges. Margins between those children remain internal. Reusing the entire accumulated bottom strut reintroduced those interior extrema after the descendant walk had correctly isolated the last edge.

## Changes

- Rebuild the clip bottom-edge strut from the clip's authored bottom margin when it has multiple in-flow children.
- Do not union the accumulated root bottom strut back into the combined through-strut for that multiple-child clip case.
- Preserve the existing accumulated-strut behavior for ordinary empty chains and the single-child `overflow: clip` through-strut case.
- Keep regression coverage in the existing `layout_test.go`; no new test file.

## Status

Production fix committed (`592edab84d3737bcd694e3aa2eead9eee45db4d7`, followed by scope correction `54e7a3a06c55392bb0571fbf6b69cc4a3e8527c7`); focused and full local validation pending. CI is ignored.

## Validation

Not run in this environment. The user can validate with:

```sh
go test ./... -run '^TestLayoutOverflowClipMultipleEmptyChildrenKeepInteriorMarginsInternal$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
