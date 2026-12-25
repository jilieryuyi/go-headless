# Stage 1544 — consecutive promoted overflow:clip siblings

- [x] Add a layout regression with two adjacent non-empty `overflow:clip` blocks promoted through nested `display:contents` wrappers.
- [x] Assert the first-to-clip-one gap is 22px (collapse of 14px and 22px).
- [x] Assert the clip-one-to-clip-two gap is 22px (collapse of 14px and 22px).
- [x] Assert the clip-two-to-last mixed-sign gap is 9px (18px and -9px).
- [x] Assert each clip retains its 10px child and parent BFC content height is 93px.
- [x] Keep the regression in existing `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests.
- CI results are intentionally ignored.

**Validation:** source committed; local execution remains pending. No production layout code changed.

**Test commits:** `3258d077b0a97b5fe7b037ad0ccb4184e5b5dcf2` (initial regression), `74f85c99a696ddbd4ea7672bdf476d146039995f` (corrected aggregate height expectation).
