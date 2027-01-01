# Stage 1728 — Nested percentage width constraints

## Scope
Validate percentage width/min-width/max-width resolution through two nested modern inline flow-root levels. The parent is first constrained by max-width and its own percentage padding/borders; the child must then resolve its percentage constraints and padding against the parent's final content width.

## Regression
Added `TestLayoutModernInlineFlowRootsResolveNestedPercentageWidthConstraintsAgainstFinalContentWidths` to the existing `layout_width_constraints_test.go`.

- Outer containing block: 400px.
- Parent: 80% width capped by 60% max-width = 240px border-box; 5% padding resolves to 20px per side, with 2px borders, leaving 196px content width.
- Atomic child: 30% width, 60% min-width, 40% max-width. The minimum wins at 117.6px border-box; 10% padding resolves to 19.6px per side, with 2px borders, leaving 74.4px content width.
- Covers LTR/RTL and both `inline flow-root` / `flow-root inline` forms.

## Progress
| Item | Status | Progress |
|---|---|---:|
| Stage 1727 full-suite validation | Passed (user-reported) | 100% |
| Add nested percentage constraint regression | Implemented | 100% |
| Update development plan and stage record | Complete | 100% |
| Stage 1728 local validation | Awaiting user execution | 0% |

## Validation
The user reports `go test ./... -count=1 -v -timeout 300s` passed before this increment. That run does not include the new Stage 1728 regression. Do not rerun tests on the user's behalf. Ignore CI entirely.


## Follow-up fix — floating-point assertion (2026-12-23)
The user reported the full suite failed in this regression because the computed content width was `74.39999999999999`, while the test compared it to `74.4` using exact float equality. This is ordinary floating-point rounding, not a layout geometry discrepancy. Updated the assertion to accept an absolute error up to `1e-9`; no production layout code was changed. Awaiting the user's next local test result.
