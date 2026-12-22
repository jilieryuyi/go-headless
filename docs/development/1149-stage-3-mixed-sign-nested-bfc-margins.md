# Stage 1149 — Mixed-sign margins around nested BFC siblings

**Status: TABLE-DRIVEN REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**

## Scope and changes

- Add two mixed-sign cases to the existing `layout_test.go`.
- Exercise negative/positive and positive/negative adjoining margins on both sides of a nested BFC inside a visibility-hidden outer BFC.
- Assert the signed collapsed gaps independently.
- Assert the nested BFC contains its child's top and bottom margins in its content height.
- Keep tests co-located; no production changes or new test source file.

## Verification

- [ ] Run Stage 1149 focused tests with a 10-second timeout.
- [ ] Run Stage 1147–1149 focused layout tests with a 10-second timeout.
- [ ] Run broader layout tests and record actual results.
- [ ] CI status is informational, not a development gate.
