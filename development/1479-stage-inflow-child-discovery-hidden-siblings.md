# Stage 1479 — first/last in-flow child discovery with hidden siblings

- [x] Add a grouped regression in the existing `layout_test.go` for first- and last-in-flow block child discovery.
- [x] Place `display:none` siblings before and after visible blocks, with nested `display:contents` wrappers on the first visible block.
- [x] Assert hidden siblings are skipped and flattened visible descendants remain the correct edge children.
- [x] Keep all coverage in the existing layout test module; no new test file.
- [ ] Run the focused regression and full local Go test suite.
- CI results are intentionally ignored.

**Validation:** pending local execution. This stage adds regression coverage only; production layout code is unchanged.
