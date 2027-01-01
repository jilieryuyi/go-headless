# Stage 1267 — nested BFC border-box min/max width and percentage margins

## Goal

Verify that percentage-based margins and width constraints on a border-box child of a nested block formatting context all use the actual containing block content width.

## Regression coverage

Added `TestLayoutNestedBFCPercentageMarginsWithBorderBoxMinMaxWidth` to the existing `layout_test.go`.

The fixture uses an 800px outer BFC and a 400px nested BFC. The target has percentage width/min-width/max-width, horizontal padding and borders, and negative/positive percentage margins.

Expected target geometry:

- Border-box min-width wins over max-width: 300px border-box.
- Horizontal padding and borders total 24px, leaving 276px content width.
- Margins resolve against 400px: left -40px and right initially 20px.
- The LTR horizontal constraint equation adjusts the right margin to 140px.
- Content X is the middle BFC content origin minus 28px.

## Status

- [x] Add regression to existing layout test file.
- [x] Keep the change scoped to nested BFC percentage reference, border-box edges, min/max constraints, and signed margins.
- [ ] Run focused local regression.
- [ ] Run full local Go test suite.
- CI results are intentionally ignored.

## Commit

`b59ed6cf5e8fc9f99d41bef8ee4d936f968968cd`
