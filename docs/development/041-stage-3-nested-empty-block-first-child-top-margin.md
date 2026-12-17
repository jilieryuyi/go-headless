# Stage 041 — Nested empty-block first-child top-margin propagation

## Scope

Allow eligible nested empty block subtrees to carry non-zero first-child top margins through the existing margin-strut path. Previously, Stage 039 conservatively rejected any nested child with a non-zero top margin, even when the parent/first-child edge was eligible for collapsing.

## Implementation

- Keep the supported empty-subtree constraints: no non-whitespace text, inline/inline-block content, vertical padding/border, non-zero height/min-height, or max-height constraint.
- Remove only the nested-child-zero-top-margin restriction.
- Rely on `layoutBlock` to collapse each eligible parent/first-child top edge locally.
- Include the original top margins in `emptyBlockMarginStrut`, which combines positive and negative extrema and carries the resulting strut to adjacent siblings.
- Do not claim support for inline formatting, floats, clearance, or BFC boundaries.

## Regression coverage

Added `TestLayoutNestedEmptyBlocksCollapseFirstChildTopMargins` to `layout_test.go`:
- Positive nested top-margin chain.
- Negative nested top-margin chain.
- Mixed positive/negative nested top-margin chain.
- Verifies empty wrapper geometry and the gap to the following sibling.

## Verification

- Test commit: `1d10dc57b4fbbe4a68c6a5dbbb275282c605d122`.
- Implementation commit: `9554defb31a5ae98545e622a4dfb35829cb8383c`.
- Initial implementation commit `9554defb31a5ae98545e622a4dfb35829cb8383c` failed the new geometry fixtures: nested top-edge margins were counted in the strut but not removed from the recovered flow origin.
- Corrective commit `c9127c45452027a0fcca568ea3fe98a2cce56fe6` subtracts the complete first-child top-edge strut when recovering the empty-subtree flow origin. Exact-head run [50183815596](https://github.com/jilieryuyi/go-headless/actions/runs/50183815596) passed test/vet on Ubuntu and Windows; macOS remained queued at last lookup.
- Stage 040 exact test commit passed Ubuntu and Windows test/vet in [Actions run 50183452339](https://github.com/jilieryuyi/go-headless/actions/runs/50183452339); macOS remained queued at last lookup.
- No local Go test execution is claimed.

## Follow-up

Test empty blocks with both top and bottom margins across more than two nested levels, then model BFC boundaries explicitly before adding float/clearance behavior.
