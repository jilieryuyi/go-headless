# Stage 1730 — Descendant percentage heights after max-height clamping

## Scope
Verify that percentage heights on descendants use the ancestor's final content height after percentage height resolution, max-height clamping, and border-box edge subtraction.

## Regression
Added `TestLayoutModernInlineFlowRootsResolveDescendantPercentageHeightsAfterAncestorMaxHeight` to the existing `layout_width_constraints_test.go`.

- Layout viewport height: 600px (definite).
- Parent: `height:60%` = 360px, `min-height:20%` = 120px, `max-height:40%` = 240px. Max-height wins over the specified height; parent border-box height is 240px.
- Parent width: 400px. Vertical padding is 10% of containing-block width = 40px per side; borders are 2px per side. Final parent content height is 156px.
- Child `height:50%` resolves against 156px = 78px.
- Grandchild `height:50%` resolves against child's definite 78px = 39px.
- Covers LTR/RTL and both modern inline flow-root display keyword orders.

## Progress
| Item | Status | Progress |
|---|---|---:|
| Stage 1729 validation | Awaiting user result | 0% |
| Add ancestor max-height / descendant percentage-height regression | Implemented | 100% |
| Assert final containing-block content height | Implemented | 100% |
| Assert nested percentage-height propagation | Implemented | 100% |
| Update development plan and stage record | Complete | 100% |
| Stage 1730 local validation | Awaiting user execution | 0% |

## Validation
No test command was run for this increment. Run `go test ./... -run '^TestLayoutModernInlineFlowRootsResolveDescendantPercentageHeightsAfterAncestorMaxHeight$' -count=1 -v`. The earlier Stage 1728 floating-point assertion fix also remains awaiting the user's next test result. Ignore CI entirely.


## Follow-up test-fixture correction
The first layout box is the root-level 800px container; the styled parent is its first child. Updated the test to traverse `boxes[0].Children[0]` and verify the expected root -> parent -> child structure. No production layout code changed. Validation remains pending user execution.


## Follow-up fixture correction (class-based lookup)
The intermediate layout-tree depth is not stable for this fixture: the previous positional lookup selected an unstyled 800px wrapper instead of the styled parent, causing the reported width/edge/descendant assertions to cascade. The regression now locates the `.parent`, `.child`, and `.grandchild` boxes through each box's source DOM class, independent of wrapper depth. No production layout code changed. Validation is pending.


## Second failure investigation
The class-based lookup still returns a box with 800px width, zero vertical padding/borders, and descendants at zero height. This indicates the selected box's computed style or the fixture's stylesheet application differs from the intended .parent rule; it is not safe to change layout production logic based only on those downstream assertions. Added failure diagnostics for the selected node's tag, attributes, and computed style to identify the exact selector/cascade mismatch on the next focused run. Validation pending.


## Containing-block width correction
The subsequent geometry (236px content width and 80px vertical padding) proved that the `.parent` styles were applied; the test had incorrectly left the body's containing-block width at the 800px viewport width. Since percentage padding resolves against that containing-block width, each 10% side was 80px. The fixture now sets `body { width: 400px; }`, making each percentage padding side 40px. Because the parent uses `box-sizing: border-box` with a 400px specified width, its expected content width is 316px (400 - 80 padding - 4 borders), while its border-box width remains 400px. The expected content height remains 156px (240 - 80 padding - 4 borders). No production layout code changed. Focused validation is pending.
