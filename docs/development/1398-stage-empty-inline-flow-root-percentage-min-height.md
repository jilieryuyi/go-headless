# Stage 1398 — definite percentage min-height for empty inline flow-root boxes

## Goal

A positive percentage `min-height` creates visible geometry only when its containing block has a definite height. The empty atomic inline promotion check must receive that containing-block sizing context instead of treating every percentage as either always resolved or always ignored.

## Implementation

- Pass the available containing-block height and definiteness flag into `shouldLayoutAtomicInlineBlock`.
- At the top-level layout entry, use the viewport height context already supplied to `layoutBlock`.
- For nested children, pass the parent's constrained content height and child definiteness state, matching the arguments used for the subsequent child layout.
- Promote an otherwise empty atomic inline box for a positive percentage `min-height` only when the containing block is definite and has positive available height.
- Let `constrainBlockContentHeight` calculate the used content height; do not duplicate percentage sizing logic in the promotion predicate.

## Regression coverage

Added `TestLayoutEmptyInlineFlowRootPercentageMinimumHeightRequiresDefiniteContainingHeight` to existing `layout_test.go`:

- A 200px definite parent and child `min-height: 25%` produce a 50px atomic inline content height.
- An auto-height parent leaves the percentage unresolved and does not promote the otherwise empty atomic inline box.
- No new test file.

## Validation

```bash
go test ./... -run '^TestLayoutEmptyInlineFlowRootPercentageMinimumHeightRequiresDefiniteContainingHeight$' -count=1 -v
go test ./... -run 'TestLayout.*InlineFlowRoot|TestLayout.*InlineBlock' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```

- **Current status:** Implementation and regression committed; local validation pending. No test result is claimed.
- CI results are intentionally ignored per project instruction.

## Follow-up regression: box-sizing

Stage 1404 adds `TestLayoutEmptyInlineFlowRootPercentageMinimumHeightBoxSizing` in the existing `layout_test.go`:

- With a 200px definite containing height and `min-height: 25%`, content-box produces 50px content height plus 14px padding/border (64px outer height).
- Border-box keeps the 50px minimum outer height and produces 36px content height after subtracting the same 14px edges.
- This verifies the existing `constrainBlockContentHeight` border-box conversion for the newly supported percentage-min-height promotion path.
- No new test file; local validation pending.
