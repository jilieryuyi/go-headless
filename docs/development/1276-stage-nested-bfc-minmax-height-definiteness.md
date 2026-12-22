# Stage 1276 — nested BFC percentage min-height with an indefinite containing block

## Goal

Verify that a percentage min-height does not resolve from an ancestor's min-height when that ancestor's own height remains auto.

## Regression

Add one focused test to the existing `layout_test.go`:

- Outer BFC has `height: auto` and a nonzero `min-height`.
- Nested BFC has `min-height: 50%`; its containing block's height is still indefinite, so this percentage constraint must not create a used-height basis.
- A descendant has `height: 50%`; the nested BFC's auto height remains indefinite, so the descendant percentage also remains unresolved.
- Natural in-flow content determines the nested BFC's content height.

## Acceptance

- [ ] Add the grouped regression to `layout_test.go`; do not create another test file.
- [ ] Assert the outer and nested BFC natural/used heights.
- [ ] Assert the descendant percentage height remains auto and follows its natural content.
- [ ] Run the focused regression, full local Go tests, and vet.
- CI results are ignored.

## Status

**PLANNED — source review found adjacent coverage for an empty block with an indefinite percentage min-height, but not this nested BFC/ancestor-min-height interaction.**
