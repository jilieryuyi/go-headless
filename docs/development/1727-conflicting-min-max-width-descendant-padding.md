# Stage 1727 — Conflicting min/max width with descendant percentage padding

## Scope
Verify the CSS min/max width precedence rule in the layout integration path: when the resolved minimum exceeds the resolved maximum, the minimum wins. Ensure percentage padding on descendants uses the final containing-block content width after that clamp.

## Changes
- Added `TestLayoutModernInlineFlowRootsResolveDescendantPaddingAfterConflictingParentMinMaxWidth` in `layout_width_constraints_test.go`.
- Covers LTR/RTL and both supported modern inline flow-root display keyword orders.
- Uses a 400px containing block, a border-box parent with 50% width, 60% min-width, 40% max-width, 10% padding, and 2px borders. The min-width wins, producing a 240px border-box and 156px content width.
- The child uses 10% padding against 156px, expecting 15.6px per side and 64.8px content dimensions from its 100px border-box.
- No production change; the regression is intentionally isolated because the existing layout test file is very large. Keep subsequent related width-constraint tests consolidated rather than creating additional files.

## Progress
| Item | Status | Progress |
|---|---|---:|
| Inspect current main and previous Stage 1726 coverage | Complete | 100% |
| Add conflicting min/max integration regression | Implemented; local validation pending | 100% |
| Record user-reported full-suite result before this increment | Passed (user-reported) | 100% |
| Validate Stage 1727 | Awaiting user execution | 0% |

## Validation
The user reported `go test ./... -count=1 -v -timeout 300s` passed before this increment. Do not claim that this new Stage 1727 regression was included in that run. Do not rerun tests on the user's behalf. CI is ignored completely.
