# Stage 039 — Nested empty-block margin struts

## Scope

Propagate adjoining vertical margin struts through a nested chain of empty in-flow block boxes. Keep this bounded to auto/zero-height empty blocks with zero vertical padding/borders and zero min-height; non-whitespace text, inline content, non-zero height constraints, max-height, and formatting-context boundaries stop the chain.

## Implementation

- Add composition for positive/negative extrema in `verticalMarginStrut`.
- Detect structurally empty nested block subtrees and normalize their content height to zero after child layout.
- Collect the margins of every box in an eligible empty subtree into one margin strut.
- Feed the complete strut into normal-flow sibling placement without pairwise summation.
- Keep all regression fixtures in `layout_test.go`.

## Regression coverage

- Positive nested chain: preceding, nested, and following margins collapse to the largest positive margin.
- Negative nested chain: collapse to the most negative margin.
- Mixed nested chain: preserve positive and negative extrema independently.
- Verify the nested wrapper remains zero content-height and following sibling geometry reflects the complete strut.

## Verification

- Code commit: `e9aadc1774217bb2b3c365f5e5e3da1f63d80b1f`.
- Exact-commit Actions run [50183116636](https://github.com/jilieryuyi/go-headless/actions/runs/50183116636): Ubuntu test/vet passed; Windows test was in progress and macOS was queued at last check. This stage remains partially verified.
- No local Go test execution is claimed.

## Follow-up

Audit parent/first-child and parent/last-child edge collapsing when nested empty chains meet the outer edges. Then design BFC boundaries as a separate increment; floats and clearance remain out of scope until BFC state is represented explicitly.
