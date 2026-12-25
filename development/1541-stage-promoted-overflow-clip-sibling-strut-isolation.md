# Stage 1541 — promoted overflow:clip sibling strut isolation

- [x] Add a parent-BFC regression with an empty block before and after an `overflow:clip` box promoted through nested `display:contents` wrappers.
- [x] Give the clip one empty descendant with mixed-sign margins so its own top/bottom margins and descendant margins form a distinct through-strut.
- [x] Assert the parent BFC retains only its authored outer edges (+11px, +13px).
- [x] Assert the first sibling, promoted clip, and last sibling retain separate margin extrema (+30px/-12px, +40px/-30px, +25px/-8px).
- [x] Keep the regression in the existing `layout_test.go`; no new test file.
- [ ] Run the focused regression and full local Go test suite.
- CI results are intentionally ignored.

**Validation:** regression source committed; local execution remains pending. Implementation is unchanged.

**Source commits:** `45ed5d0fcbe69665dc07ac92557bd85b7e999e94`, `efb9d57cdc8d357a54872a4be70d342c40dfd223`, `3483d2059009dec8b756365550fcbfc36dd2ff83`.
