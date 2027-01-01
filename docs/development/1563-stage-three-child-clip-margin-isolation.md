# Stage 1563 — three-child overflow:clip outer-edge margin isolation

Date: 2026-12-23  
Target branch: `main`

## Goal

Ensure neither interior sibling margin boundary in a three-child empty `overflow:clip` sequence contaminates the clip's externally propagated top/bottom margin struts.

## Regression coverage

Added `TestLayoutOverflowClipThreeEmptyChildrenKeepInteriorMarginsInternal` to the existing root `layout_test.go`.

- Uses three empty visible children, each promoted through `display:contents`.
- Gives the first child's bottom margin and middle child's top/bottom margins extreme positive/negative values; these are interior sibling boundaries.
- Adds hidden extreme-margin nodes between visible children.
- Verifies the clip top-edge strut is only (+5,-11), from clip top and first child's top edge.
- Verifies the bottom-edge and combined outer struts are only (+6,-23), from clip bottom and last child's bottom edge.
- Verifies flattened layout boxes map to the intended source DOM nodes and the parent flow-root BFC blocks descendant margin propagation.
- Adds no test file and makes no production-code change.

## Commits

- Regression: `e1c6575a22c64cbbcd9b2c4d07fe7cabcde7ee16`.
- Removed an unnecessary reference to an unimported DOM node type, using direct source-node mapping assertions instead: `ee9e065be3704f5b1baa51c21daef8610e83c533`.

## Status

- [x] Regression authored and committed directly to `main`.
- [x] Test grouped in existing `layout_test.go`.
- [x] Development plan and roadmap updated.
- [ ] Focused test execution.
- [ ] Related layout test execution.
- [ ] Full local `go test ./... -count=1 -v -timeout 10s`.
- [ ] Local `go vet ./...`.
- [x] CI ignored by instruction.

**Validation is pending.** No local test or vet success is claimed.


## Compile-error follow-up

The reported duplicate declaration was resolved by removing the redundant second test body and retaining the earlier nested-`display:contents` regression, which already exercises the three-child margin-strut and DOM mapping cases. The redundant body also contained the undefined `xhtml` reference; the retained test requires no such import. Fix commit: `09e5b98df4cc873234494eef133d34696a2b2f34`.

Local execution of the reported Go test command is still pending; no passing result is claimed.
