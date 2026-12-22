# Stage 1459 — signed margins on hidden promoted modern inline flow-root

## Goal

Extend the hidden modern inline flow-root regression to cover negative as well as positive adjacent margins. This verifies that the atomic inline boundary is preserved without incorrectly normalizing signed margin arithmetic.

## Regression coverage

- Expanded `TestLayoutHiddenPromotedModernInlineFlowRootSeparatesAdjacentBlockMargins` in the existing `layout_test.go`.
- Covers both `inline flow-root` and `flow-root inline`.
- Retains two nested `display:contents` wrappers and `visibility:hidden`.
- Positive margins assert 30px leading and 40px trailing gaps.
- Negative margins assert -30px leading and -40px trailing gaps.
- Both cases assert the hidden atomic box retains its 10px child geometry.
- No production code change and no new test file.

## Status

- [x] Add positive and negative signed-margin regression cases.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
