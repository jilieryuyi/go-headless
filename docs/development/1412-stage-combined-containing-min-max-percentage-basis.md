# Stage 1412 — Combined containing-block min/max constraints determine descendant percentage basis

## Goal

Verify the used-height resolution order when a containing block has both `min-height` and `max-height`, and ensure descendants resolve percentage max-height against the final used content height.

## Regression coverage

Added `TestLayoutInlineFlowRootPercentageMaxHeightUsesContainingBlockMinMaxResolution` to the existing `layout_test.go` layout test group.

- Parent has `height: 300px`, `min-height: 260px`, and `max-height: 240px`.
- CSS min-height precedence means the parent's used content height is 260px, despite the smaller max-height.
- The atomic inline `flow-root` descendant has `max-height: 50%`, so its border-box limit is 130px.
- With 14px of child vertical padding and borders, `content-box` yields 130px content / 144px outer height; `border-box` yields 116px content / 130px outer height.
- The natural descendant content height remains 180px.

## Production impact

No production code changed. This stage adds a regression case combining the parent min/max resolution rule with the percentage-basis propagation covered in Stages 1410 and 1411.

## Status

- Regression committed: `7f23cf45299434a3f4f8eb821b71dc788ee1b098`.
- Development plan updated: `950070803b7423d933176dec4f106da1d0f43394`.
- Local focused and full test execution: **pending**; no local repository shell is available in this session.
- CI results are intentionally ignored.
