# Stage 1268 — nested RTL border-box min/max percentage margins

## Goal

Verify that nested containing-block percentage resolution, border-box min/max sizing, signed margins, and RTL over-constraint correction compose correctly.

## Regression coverage

Added `TestLayoutNestedBFCRTLBorderBoxMinMaxPercentageMargins` to the existing `layout_test.go`.

The fixture uses an 800px outer BFC and a 400px nested RTL BFC. The target uses border-box sizing, width 50%, min-width 75%, max-width 60%, 24px total horizontal padding/border, and margins of -10% and 5%.

Expected geometry:

- Border-box min-width wins: 300px; content width is 276px after edge deductions.
- Percentage margins initially resolve to -40px and 20px.
- RTL over-constraint correction adds 120px to the left margin, yielding 80px; right margin remains 20px.
- Content X is 92px beyond the nested containing block's content origin.

## Status

- [x] Add regression to the existing layout test file.
- [x] Cover RTL allocation together with nested BFC and border-box constraints.
- [ ] Run focused local regression.
- [ ] Run full local Go test suite.
- CI results are intentionally ignored.

## Commit

`43da8ee8f5de2202f5bf84b1070270c337a8ff86`
