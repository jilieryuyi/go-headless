# Stage 1729 — Percentage height constraints and vertical padding reference

## Scope
Cover the orthogonal reference axes used by CSS sizing: percentage height/min-height/max-height resolve against a definite containing-block content height, while percentage padding on all four sides resolves against the containing-block content width.

## Regression
Added `TestLayoutModernInlineFlowRootsResolveConflictingPercentageHeightConstraintsAndWidthBasedPadding` to the existing `layout_width_constraints_test.go`.

- Parent definite content box: 400px × 200px.
- Child border-box height: 50% = 100px; min-height: 60% = 120px; max-height: 40% = 80px. The minimum wins, producing a 120px border-box height.
- Child vertical padding: 10% of the parent's 400px content width = 40px per side. With 2px borders, child content height is 36px.
- Child horizontal border-box width: 100px; 40px padding per side and 2px borders leave 16px content width.
- Covers LTR/RTL and both modern inline flow-root display keyword orders.

## Progress
| Item | Status | Progress |
|---|---|---:|
| Stage 1728 full-suite validation | Passed (user-reported) | 100% |
| Add definite percentage height regression | Implemented | 100% |
| Assert vertical padding uses containing-block width | Implemented | 100% |
| Update development plan and stage record | Complete | 100% |
| Stage 1729 local validation | Awaiting user execution | 0% |

## Validation
The user reports `go test ./... -count=1 -v -timeout 300s` passed before this increment. That run does not include the new Stage 1729 test. Do not rerun tests on the user's behalf. Ignore CI entirely.


## Follow-up test-fixture correction
The first layout box is the root-level 800px container, not the styled 400px `.parent`. Updated the regression to traverse `boxes[0].Children[0]` before asserting the parent dimensions. No production layout code changed. Validation remains pending user execution.
