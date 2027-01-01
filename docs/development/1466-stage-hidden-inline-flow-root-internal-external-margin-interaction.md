# Stage 1466 — combine internal empty-child and external sibling margin signs

## Scope

Extend the existing hidden promoted modern inline flow-root regression to exercise the interaction between the child's internal empty-block margin strut and the atomic box's external sibling margins.

## Cases added

- Internal child margins +11px/-7px produce a 4px atomic content height, while external first/atomic/last margins 12px/-18px/-15px/25px produce leading and trailing gaps -6px and +10px.
- Internal child margins -7px/-11px clamp the atomic content height to 0px, while external margins -12px/+18px/+15px/-25px produce gaps +6px and -10px.

These cases ensure internal BFC sizing remains independent from surrounding sibling margin-collapse struts.

## Status

- [x] Add combined internal/external positive-negative margin cases to the existing table-driven regression.
- [x] Retain independent atomic height, child height, and leading/trailing gap assertions.
- [x] Keep tests in layout_test.go; no production change or new test file.
- [ ] Run focused regression and full local Go test suite; validation pending.
- [x] Ignore CI results as a development gate.
