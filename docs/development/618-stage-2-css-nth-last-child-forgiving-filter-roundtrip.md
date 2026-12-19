# Stage 618 — :nth-last-child() nested forgiving-filter round-trip

**Status: PLANNED**

## Objective
Verify nested forgiving selector-list recovery remains stable when used inside the `of S` filter of `:nth-last-child()`, including sibling counting from the end.

## Plan
- [ ] Add a colocated test in root `css_test.go` with an invalid UTF-8 branch inside nested `:is()` and a valid sibling-filter branch.
- [ ] Verify `:nth-last-child(An+B of S)` counts only elements matching the surviving filter.
- [ ] Serialize and reparse the selector, then assert the same last-child matching result.
- [ ] Assert specificity and computed-style cascade remain unchanged.
- [ ] Change production code only if a reproducible defect is demonstrated.
- [ ] Run focused/full Go tests, vet, and exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 619.

## Constraints
- Work directly on `main`.
- Keep CSS tests in root `css_test.go`.
- Archive progress in this record, aggregate plan, and roadmap.
