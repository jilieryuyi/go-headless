# Stage 1460 — mixed-sign margins around hidden promoted inline flow-root

## Goal

Complete signed-margin coverage for the hidden modern inline flow-root boundary promoted through nested display:contents. Positive-only and negative-only cases do not prove that adjacent margins remain separate when their signs differ.

## Regression coverage

- Extend TestLayoutHiddenPromotedModernInlineFlowRootSeparatesAdjacentBlockMargins and TestLayoutModernInlineFlowRootListItemSeparatesAdjacentBlockMargins in layout_test.go.
- Retain both valid display keyword orders: inline flow-root and flow-root inline.
- Retain visibility:hidden, two nested display:contents wrappers, and the 10px atomic child.
- Add mixed-sign leading and trailing margin pairs to both grouped regressions: +12 + (-18) = -6px leading gap and -15 + 25 = 10px trailing gap; -12 + 18 = 6px leading gap and 15 + (-25) = -10px trailing gap.
- Keep all regression cases in the existing layout test file; no new test file.

## Status

- [x] Add both mixed-sign combinations to the hidden promoted inline flow-root regression.
- [x] Extend the list-item inline flow-root sibling-margin regression with the same mixed-sign controls.
- [x] Preserve positive-only and negative-only controls.
- [x] Record the stage in the roadmap and development plan.
- [ ] Run the focused layout regression and full local Go test suite; validation remains pending.
- [x] Ignore CI results as a development gate.

## Implementation

- Production layout code is unchanged: this stage strengthens regression coverage for the existing atomic-inline margin boundary.
- CI results are intentionally ignored.
