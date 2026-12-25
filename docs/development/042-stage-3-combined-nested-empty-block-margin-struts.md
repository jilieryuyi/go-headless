# Stage 042 — Combined nested empty-block top/bottom margin struts

## Scope

Exercise a multi-level empty block subtree where every level has both top and bottom margins, and the subtree sits between non-empty siblings. This validates the interaction between first-child top-edge collapse, last-child bottom-edge collapse, and the complete empty-subtree strut.

## Regression coverage

Added `TestLayoutNestedEmptyBlocksCollapseCombinedTopAndBottomMargins` to `layout_test.go`:
- Three nested empty block levels.
- Positive-only margin chain.
- Negative-only margin chain.
- Mixed positive/negative margins across top and bottom edges.
- Assert all nested content heights remain zero and verify the following sibling's position relative to the preceding sibling.

## Implementation

No production algorithm change is included in this stage. The goal is to validate the current edge-strut composition with a deeper combined fixture before expanding formatting-context behavior.

## Verification

- Test commit: `6c29cf130c5bd3707045e15117ed0136aa9313f6`.
- Initial test commit `6c29cf130c5bd3707045e15117ed0136aa9313f6` exposed a flow-origin bug: the recursive top-edge strut was subtracted from the outer box even though `layoutBlock` had positioned it using only the immediate parent/first-child collapse.
- Corrective implementation commit `8b61d065c5187fe1f2329a25e147e4a5997d911b` now subtracts only that local collapsed top edge while retaining the full recursive strut for sibling propagation.
- Corrected implementation commit `8b61d065c5187fe1f2329a25e147e4a5997d911b` passed `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu and Windows in [run 50184084889](https://github.com/jilieryuyi/go-headless/actions/runs/50184084889); macOS remains queued at last lookup.
- Stage 041 corrected code commit `c9127c45452027a0fcca568ea3fe98a2cce56fe6` passed test/vet on Ubuntu and Windows in [run 50183815596](https://github.com/jilieryuyi/go-headless/actions/runs/50183815596); macOS remained queued at last lookup.
- No local Go test execution is claimed.

## Follow-up

If the combined chain is stable, model block formatting context boundaries explicitly and add fixtures proving margins do not collapse through BFC-establishing descendants.
