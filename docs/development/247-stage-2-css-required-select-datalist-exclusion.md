# Stage 247 — CSS required select datalist option-list exclusion

## Goal

Exclude option descendants of datalist elements from a select element's option list when analyzing static required-select validity.

## Plan and progress

- [ ] Audit option-list exclusion boundaries for datalist descendants.
- [ ] Stop select option enumeration when entering a datalist subtree, just as it stops at nested select subtrees.
- [ ] Add root `css_test.go` DOM-level regressions proving datalist options cannot satisfy or override the owning select's required constraint.
- [ ] Run full tests, vet, cross-platform CI, and bounded CSS fuzz; continue development regardless of CI failures.

## Scope

- Static DOM analysis only; no change to valid select markup behavior.
- CSS tests remain colocated in root `css_test.go`.
- Preserve nested-select, optgroup, placeholder, disabled, multiple, and display-size semantics.

## Progress log

- Follow-up audit of option-list membership identified datalist descendants as excluded from a select's option list. The centralized traversal currently stops at nested select elements but still descends into other subtrees.

## Commits

- Plan: pending.
- Implementation: pending.
- Tests: pending.
- Verification: pending.
