# Stage 1307 — inline outer document root filtering

## Symptom

`TestDocumentLayoutSkipsAllInlineOuterDisplayRoots/inline-block` observed one root LayoutBox where the block-only document layout entry point must return none.

## Cause

The atomic inline-block exception is valid for eligible descendants inside an existing block formatting traversal. It is not valid for the document root traversal. An inline-block `html` root with a block child passed `shouldLayoutAtomicInlineBlock`, and was incorrectly emitted as a root box.

## Change

- Document-level traversal now skips every inline-outer root unconditionally.
- Descendant traversal retains the Stage 1306 atomic inline-block qualification.
- Existing regression coverage is reused; no additional test file was created.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestDocumentLayoutSkipsAllInlineOuterDisplayRoots|TestLayoutInlineContentSeparatesBlockSiblingMargins|TestLayoutInlineContentBlocksParentEdgeMarginCollapse|TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
