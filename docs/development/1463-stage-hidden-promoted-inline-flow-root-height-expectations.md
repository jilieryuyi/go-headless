# Stage 1463 — correct atomic inline flow-root height expectations

## Reported failure

The reported assertion compared the atomic inline flow-root content height directly with the child content height. These are separate layout measurements and must be asserted independently. The grouped test now records an explicit expected atomic content height for every case, rather than relying on the zero value of an omitted table field.

## Fix

- Set expected atomic content height to 10px for the four non-empty 10px child cases (positive, negative, and both mixed-sign margin combinations).
- Keep the empty child expectation at 0px.
- Keep the empty child with 7px/11px adjoining margins at 11px atomic content height, while asserting the child itself remains 0px high.
- Continue asserting the child node and child content height independently from the atomic container content height.
- No production layout algorithm change and no new test file.

## Status

- [x] Correct expected atomic heights for non-empty child cases.
- [x] Preserve independent child-height assertions and empty-child margin case.
- [x] Update development plan and roadmap.
- [ ] Re-run the focused test and full local suite; validation pending.
- [x] Ignore CI results as a development gate.

