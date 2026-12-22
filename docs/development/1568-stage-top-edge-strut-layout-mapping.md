# Stage 1568 — validate top-edge margin-strut layout mapping

Date: 2026-12-23  
Branch: `main`

## Finding

The resolved-box helper `layoutBoxTopMarginStrut` recursively followed `box.Children[0]` after finding the first in-flow block child in the flattened DOM. Unlike `emptyBlockTopMarginStrut`, it did not verify that this layout box represented the DOM child. A stale, malformed, or otherwise mismatched layout tree could therefore inject an unrelated box's top margin into the ancestor's reconstructed edge strut.

## Fix

- Resolve the first in-flow block child as before.
- Check `layoutBoxMatchesNode(box.Children[0], first)` before descending.
- On mismatch, preserve only the current box's own top margin strut.
- Added `TestLayoutBoxTopMarginStrutRejectsMismatchedFirstChildBox` to the existing root `layout_test.go`. The fixture gives the unrelated layout child a deliberately extreme +900px margin and verifies it cannot leak into the ancestor's +12px edge strut.

No new test file was created.

## Commits

- Production guard: `5a6d97f1fafd5204375d71170c221993f5d215e8`.
- Regression test: `c9fc0455a9b8126526c34b5dd13287e63ad3df2f`.

## Status

- [x] Identify and fix the missing DOM/layout identity guard.
- [x] Add focused regression to existing `layout_test.go`.
- [x] Commit directly to `main`.
- [ ] Run focused and adjacent layout tests locally.
- [ ] Run full local `go test ./... -count=1 -v -timeout 10s`.
- [ ] Run local `go vet ./...`.
- [x] Ignore all CI results.

**Local validation pending.** No test/vet success is claimed.
