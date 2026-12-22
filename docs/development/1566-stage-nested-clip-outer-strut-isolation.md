# Stage 1566 — nested empty wrappers isolate clip interior margins from outer edge struts

Date: 2026-12-23  
Branch: `main`

## Goal

Verify that changing the positive/negative margins of an interior empty sibling inside a multi-child `overflow:clip` cannot contaminate the top/bottom edge extrema collected by multiple ordinary empty ancestors.

## Regression

Added `TestLayoutNestedEmptyWrappersKeepClipInteriorMarginsOutOfOuterStruts` to the existing root `layout_test.go`.

The two fixtures retain the same outer structure and edge margins while changing only the middle empty child's margins:

- Baseline interior margins: `+90px / -130px`.
- Extreme interior margins: `+900px / -800px`.
- Ancestor chain: flow-root parent → ordinary outer wrapper → ordinary middle wrapper → `overflow:clip`.
- Three visible empty children are promoted through `display:contents`; hidden extreme-margin nodes are included at the first/last edges.

The test checks source-node/layout-box identity and independently verifies top and bottom edge extrema for the outer wrapper, middle wrapper, and clip. Expected outer/middle edges are `(+20,-11)` and `(+6,-30)`; the clip's own edges are `(+5,-11)` and `(+6,-23)`.

No production code was changed and no new test file was added.

## Commit

- Regression: `0af3af0c89bc8136e1f778a5f15c9745ffc19315`.

## Status

- [x] Regression authored and committed directly to `main`.
- [x] Existing `layout_test.go` reused.
- [x] Covers both signs and nested outer-edge collection.
- [ ] Run focused and adjacent layout tests.
- [ ] Run full local `go test ./... -count=1 -v -timeout 10s`.
- [ ] Run local `go vet ./...`.
- [x] Ignore CI results.

**Local validation pending.** No test or vet success is claimed.

## Follow-up

- Corrected the regression's slice loop to discard the unused index before finalizing the test commit.
- Test correction commit: `6e7936c3ba8d615daa8116a350d232e0b6065fd6`.
- Local execution is still pending; the current environment cannot resolve `github.com` for a local clone. This is an environment limitation, not a CI result.
