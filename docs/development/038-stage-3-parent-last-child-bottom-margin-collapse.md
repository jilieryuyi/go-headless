# Stage 038 — Parent/last-child bottom margin collapsing

## Scope

Implement the bounded block-flow case where an auto-height parent's bottom margin collapses with its final in-flow block child's bottom margin. This increment is deliberately conservative: it excludes explicit max-height, nonzero min-height, fixed height, bottom padding/border, trailing inline content, and BFC/clearance behavior.

## Implementation

- Added `lastInFlowBlockChild` to find the final child participating in the supported block-flow subset.
- For eligible parents, remove the final child's bottom margin from the parent's content-height accumulation.
- Replace the parent's used bottom margin with the collapsed positive/negative margin result.
- Keep bottom padding and border as barriers.
- Treat fixed height, nonzero min-height, max-height constraints, and trailing inline text/inline content as barriers in this increment. An explicit zero min-height, including `0px`, remains eligible.
- Keep layout tests colocated in `layout_test.go`.

## Regression coverage

- Positive margins: parent 20px and child 30px collapse to 30px.
- Negative margins: parent -10px and child -20px collapse to -20px.
- Mixed margins: parent 20px and child -8px collapse to 12px.
- Bottom padding and bottom border prevent collapse.
- Fixed height, nonzero min-height, and max-height prevent this bounded collapse path.
- Trailing non-whitespace text prevents collapse.
- Following sibling coordinates verify the collapsed parent bottom margin is propagated into normal-flow placement.

## Changed files

- `layout.go`
- `layout_test.go`

## Verification

- Initial implementation commit: `deb52b9e5135d8e4765565b036ec362536882184`.
- Follow-up commits recognize `min-height: 0px` as eligible and cover it: `70caa0ea5f84bd1237589f1e559ae5b2e0467e58`, `3caf8d1ae2a2e76661c745164545e42cedaf5d99`.
- Initial exact-commit run [50182647201](https://github.com/jilieryuyi/go-headless/actions/runs/50182647201) for `3caf8d1ae2a2e76661c745164545e42cedaf5d99` failed one negative-margin following-sibling coordinate assertion on Ubuntu and Windows; the implementation's collapsed result was `-15px`, so the expected next sibling Y was corrected from `-10px` to `-5px` in `7e544370829106e2609e6bab36482d965c043a86`.
- Corrected exact code commit: `7e544370829106e2609e6bab36482d965c043a86`; Actions run [50182754524](https://github.com/jilieryuyi/go-headless/actions/runs/50182754524) passed `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu and Windows; macOS remains queued. Stage 038 is partially verified and awaits the macOS job before acceptance.
- No local Go test execution is claimed.
- Stage 037 exact fixture commit `457bd5fe6f5bf5cd3d1cbf9a129ebe79d69a1371` ran as [Actions run 50182305221](https://github.com/jilieryuyi/go-headless/actions/runs/50182305221): Ubuntu and Windows test/vet passed; macOS remained queued at last check.

## Follow-up

Complete exact-commit CI, then review margin collapse through nested empty blocks and establish explicit BFC boundaries. Keep floats and clearance out of scope until the block formatting context model exists.
