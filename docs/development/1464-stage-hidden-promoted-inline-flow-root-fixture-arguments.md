# Stage 1464 — fix hidden promoted inline flow-root test fixture arguments

## Reported failure and root cause

The grouped regression had eight numeric format placeholders in its CSS template, but supplied the numeric arguments in the wrong order. The `.atomic-child` height placeholder received `lastTop`; subsequent child margin placeholders and `.last` margin-top were shifted as well. This made generated HTML differ from the table case definitions, producing misleading geometry failures across both display keyword orders.

## Fix

- Align fmt.Sprintf arguments with the CSS declaration order: first sibling bottom margin, display value, atomic top/bottom margins, child height, child top/bottom margins, and final sibling top margin.
- Preserve all existing positive, negative, mixed-sign, empty-child, and internal child-margin cases.
- Keep independent assertions for atomic container height, child content height, and external leading/trailing gaps.
- No production layout change and no new test file.

## Status

- [x] Correct CSS fixture argument ordering.
- [x] Preserve all regression scenarios and independent geometry assertions.
- [x] Update development plan and roadmap.
- [ ] Re-run focused regression and full local test suite; validation pending.
- [x] Ignore CI results as a development gate.

