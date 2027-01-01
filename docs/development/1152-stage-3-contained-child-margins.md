# Stage 1152 — Contained child margins

Status: regression committed; local validation pending.

- [x] Add regression for an ordinary empty sibling before a nested BFC.
- [x] Assert the 25px collapsed sibling gap, 40px contained top margin, 58px inner height and 118px outer height.
- [ ] Run focused and broader tests with a 10-second timeout.

No production changes. CI is not a development gate.
