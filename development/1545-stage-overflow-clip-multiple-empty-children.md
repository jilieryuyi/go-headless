# Stage 1545 — overflow:clip with multiple empty children

- [x] Add a regression for an empty `overflow:clip` containing two empty in-flow block siblings.
- [x] Assert the clip's outer-edge strut contains only the clip/first-child top edge and clip/last-child bottom edge: (+6px, -23px).
- [x] Use deliberately large positive interior sibling margins (+100px and +90px) to ensure they do not leak through the clip's outer edges.
- [x] Assert the containing parent BFC bottom-edge strut remains (+6px, -23px).
- [x] Keep the test in existing `layout_test.go`; no new test file or production changes.
- [ ] Run focused and full local Go tests.
- CI results are intentionally ignored.

**Validation:** regression source committed; local execution remains pending.

**Test commit:** `9a685ad6d7b5cbf03cdfce89088eda889fc9040f`.
