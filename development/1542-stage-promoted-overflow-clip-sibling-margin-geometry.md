# Stage 1542 — promoted overflow:clip sibling margin geometry

- [x] Add a layout-level regression with an ancestor `display:flow-root` and two nested `display:contents` wrappers.
- [x] Place a non-empty `overflow:clip` block between two block siblings.
- [x] Assert the first-to-clip gap is 30px (collapse of 30px and 17px).
- [x] Assert the clip-to-last gap is 25px (collapse of 19px and 25px).
- [x] Assert the clip retains its 10px child and the ancestor BFC content height includes both sibling gaps (85px).
- [x] Keep the regression in the existing `layout_test.go`; no new test file.
- [ ] Run the focused regression and full local Go test suite.
- CI results are intentionally ignored.

**Validation:** test source committed; local execution remains pending. No production layout implementation was changed.

**Test commit:** `6f5c39a7c50fffd1931bc5f73b649af3b51037ba`.
