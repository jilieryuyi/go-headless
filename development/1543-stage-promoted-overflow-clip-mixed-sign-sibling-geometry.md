# Stage 1543 — promoted overflow:clip mixed-sign sibling geometry

- [x] Add a layout regression under an ancestor `display:flow-root` with nested `display:contents` wrappers.
- [x] Place a non-empty `overflow:clip` between two 10px block siblings.
- [x] Assert the leading mixed-sign collapse: 17px + (-12px) = 5px.
- [x] Assert the trailing mixed-sign collapse: 25px + (-19px) = 6px.
- [x] Assert the parent BFC content height is 41px (10 + 5 + 10 + 6 + 10).
- [x] Keep the test in the existing `layout_test.go`; no new test file.
- [ ] Run the focused regression and full local Go test suite.
- CI results are intentionally ignored.

**Validation:** test source committed; local execution remains pending. No production layout implementation was changed.

**Test commit:** `46ab03c8d574b6955267aecab0b10acc1e6f8ba2`.
