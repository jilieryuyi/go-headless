# Stage 1269 — descendant percentage margins after nested BFC min/max sizing

## Goal

Ensure descendant percentage margins use the nested BFC's final content width after that BFC's own percentage min/max-width constraints have been applied.

## Regression coverage

Added `TestLayoutNestedBFCPercentageMarginsUseConstrainedContentWidth` to the existing `layout_test.go`.

The fixture uses an 800px outer BFC. The middle BFC specifies width 25%, min-width 75%, and max-width 50%; min-width wins, producing a 600px content width. Its child has auto width and percentage margins on all four sides.

Expected geometry:

- Middle content width: 600px (75% min-width overrides 50% max-width).
- Child margins: left 60px, right 30px, top 60px, bottom 30px.
- Child auto content width: 510px.
- Child content origin: middle content origin + (60px, 60px).

## Status

- [x] Add regression to existing `layout_test.go`.
- [x] Cover percentage margin resolution after the containing BFC's min/max-width clamp.
- [x] Assert all four margins, auto width, and content origin.
- [ ] Run focused local regression.
- [ ] Run full local Go test suite.
- CI results are intentionally ignored.

## Commit

`5d6f2ac04d3d090a0c227c3800ce21f18f944f7d`
