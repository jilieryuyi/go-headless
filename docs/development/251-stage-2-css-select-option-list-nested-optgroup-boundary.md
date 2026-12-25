# Stage 251 — CSS select option-list nested optgroup boundary

## Goal

Match the HTML option-list traversal boundary for nested optgroup elements. An optgroup nested inside another optgroup is not a valid option-list container; options beneath that nested group must not be counted by the owning select.

## Plan and progress

- [x] Audit option-list traversal against the HTML Standard tree-walk exclusions.
- [x] Stop traversal when an optgroup is encountered beneath an already-entered optgroup, including intervening wrapper nodes.
- [x] Add root `css_test.go` DOM-level regressions proving nested optgroup options cannot satisfy required validity or override a placeholder.
- [ ] Run full tests, vet, cross-platform CI, and bounded CSS fuzz; continue regardless of CI failures.

## Scope

- Select option-list enumeration and required validity only.
- Preserve top-level optgroup options, disabled optgroup behavior, datalist and nested-select exclusions, and direct-child placeholder detection.
- CSS tests remain in root `css_test.go`.

## Progress log

- Audit found `cssSelectOptions` descends through arbitrarily nested optgroups. The HTML option-list traversal excludes descendants of an optgroup when another optgroup is already between it and the select.

## Commits

- Plan: pending.
- Plan: `a5e4aaa1cc7fcbd8d26892d195350a260336db85`.
- Implementation: `fe2c7944c24406e92d9eed11183cfd312ae7f6d4`.
- Tests: `4c797c05acbfbd90b44db59101f9a4d734d5dfe2`.
- Verification: Go run `50297180872` queued; CSS fuzz run `50297180989` in progress.
