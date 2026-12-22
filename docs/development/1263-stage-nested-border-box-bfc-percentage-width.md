# Stage 1263 — nested border-box BFC percentage width propagation

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Verify a max-width-constrained border-box flow-root ancestor passes its final content width to descendants.
- [x] Verify a nested border-box flow-root resolves its percentage width against the immediate ancestor content width, not its border-box width.
- [x] Verify descendant percentage min/max-width constraints use the nested BFC's final content width after padding and border deductions.
- [x] Compare an `overflow:hidden` BFC and verify its descendant percentages use the scroller's content width.
- [x] Keep both tests in `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

## Expected geometry

- Nested flow-root chain: outer content width 556px; middle content width 254px; target content width 166.5px.
- Overflow BFC chain: parent content width 800px; scroller content width 376px; target content width 258px.
