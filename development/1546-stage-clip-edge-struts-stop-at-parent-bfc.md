# Stage 1546 — clip edge struts stop at parent BFC

- [x] Strengthen Stage 1545's multiple-empty-child regression to inspect the clip's top and bottom edge struts independently.
- [x] Assert clip top edge is (+5px, -11px), using only the clip and first child's adjoining top margins.
- [x] Assert clip bottom edge is (+6px, -23px), using only the clip and last child's adjoining bottom margins.
- [x] Assert the combined clip through-strut is (+6px, -23px); interior +100px/+90px sibling margins remain internal.
- [x] Correct the ancestor expectation: the parent is `display:flow-root`, so its BFC boundary must stop descendant margins and both parent edge struts are (0,0), not the clip's (+6px,-23px).
- [x] Keep all coverage in existing `layout_test.go`; no new test file or production changes.
- [ ] Run focused and full local Go tests.
- CI results are intentionally ignored.

**Validation:** test source committed; local execution remains pending.

**Test commit:** `3ee17036db6a82056831f9ad89bfdecb0abc59fb`.
