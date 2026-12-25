# Stage 1275 — descendant percentage height after min-height clamp

## Scope

Stage 1274 covered a definite specified height reduced by max-height. This stage covers the inverse constraint: min-height raises the used height, including min-over-max precedence and border-box edge conversion.

## Regression

Added `TestLayoutNestedBFCMinHeightClampResolvesDescendantPercentageAgainstUsedHeight` to the existing `layout_test.go`.

Fixture:
- Outer BFC: definite 400px content height.
- Middle BFC: border-box `height: 100px; min-height: 200px; max-height: 150px`, with 30px total vertical padding and borders.
- Min-height wins over max-height; used border-box height is 200px and content height is 170px.
- Descendant height: 50%, expected 85px.

## Status

- [x] Add grouped regression to existing `layout_test.go`.
- [x] Cover min-over-max precedence and border-box conversion.
- [x] Verify descendant percentage uses final constrained content height.
- [ ] Run focused local regression.
- [ ] Run full local Go test suite.
- CI ignored.

## Commits

- Regression: `c2e0c28634eaf585a1f9a27b75f98083b273ba8a`
