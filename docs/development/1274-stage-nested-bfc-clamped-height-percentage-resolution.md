# Stage 1274 — descendant percentage height under clamped specified height

## Scope

A block with an explicit definite height can also have min/max-height constraints. Descendant percentage heights must use the containing block's constrained used content height, rather than the pre-clamp specified content height.

## Regression

Added `TestLayoutNestedBFCClampedBorderBoxHeightResolvesDescendantPercentageAgainstUsedHeight` to the existing `layout_test.go`.

Fixture:
- Outer BFC: definite 400px content height.
- Middle BFC: border-box `height: 200px; max-height: 100px`, with 30px total vertical padding and borders.
- Middle used content height: 70px.
- Descendant height: 50%, expected 35px (not 85px from the pre-clamp 170px content height).

## Implementation

- Extracted `constrainBlockContentHeight` to apply max-height before min-height, including border-box edge conversion.
- For explicitly specified heights, apply constraints before laying out descendants and pass the constrained content height as their definite containing-block height.
- For auto heights, retain post-content constraint handling; auto height does not become definite merely because min/max-height clamps it.

## Status

- [x] Add nested BFC regression in `layout_test.go`.
- [x] Resolve descendant percentages against constrained used height.
- [x] Preserve auto-height definiteness behavior.
- [x] Reuse existing test file.
- [ ] Focused local test.
- [ ] Full local Go test suite.
- CI ignored.

## Commits

- Regression: `196c22e6a0c485f54dda5e7a44d40d09fb214e4a`
- Implementation: `2ca0937cfb87eb83973dc45971ecd27a2155f692`
