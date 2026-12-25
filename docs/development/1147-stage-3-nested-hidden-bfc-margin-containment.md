# Stage 1147 — Nested BFC margin containment inside visibility-hidden BFC

**Status: GROUPED REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

## Scope

Verify that visibility inheritance does not alter nested block formatting context margin isolation. The outer hidden BFC must contain the nested BFC's external margins, while the nested BFC contains its child's margins.

## Changes

- Add one table-driven regression to the existing `layout_test.go`.
- Vary the nested BFC child's top margin from 10px to 40px.
- Verify the 30px difference changes the outer hidden BFC content height by 30px.
- Verify the outer hidden BFC's external top and bottom sibling gaps remain stable.
- Keep related layout coverage co-located; no new test source file.

## Verification

- [ ] Run the focused Stage 1147 regression with a 10-second timeout.
- [ ] Run focused visibility-hidden/BFC margin tests with a 10-second timeout.
- [ ] Run the complete test suite and vet with 10-second timeouts.
- [ ] Record actual local results; CI is informational and does not block continued development.

## Next

Continue with nested empty/non-empty BFC combinations and inspect any failing geometry before changing production layout logic.
