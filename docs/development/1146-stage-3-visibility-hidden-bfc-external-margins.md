# Stage 1146 — Visibility-hidden BFC external and contained margins

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

## Scope

Clarify the distinction between a visibility-hidden block formatting context (BFC) root's external margins and its in-flow descendants' internal margins.

## Changes

- Added a grouped regression to `layout_test.go`.
- Verify the hidden BFC root's top margin collapses with the preceding BFC sibling.
- Verify the hidden BFC root's bottom margin collapses with the following BFC sibling.
- Verify the BFC child's positive top and negative bottom margins remain contained and contribute to the BFC root's content height.
- Keep the test in the existing layout test file; no new test package or fixture file.

## Verification

- [ ] Run the focused Stage 1146 test with a 10-second timeout.
- [ ] Run the layout package tests with a 10-second timeout.
- [ ] Run the full CGO-disabled test suite with a 10-second timeout.
- [ ] Run CGO-disabled vet with a 10-second timeout.
- CI status is informational and does not stop the next development increment.

## Next

Continue auditing BFC external sibling-margin behavior and empty/non-empty descendant boundaries. Do not broaden the implementation beyond geometry cases supported by the current block-flow model.
