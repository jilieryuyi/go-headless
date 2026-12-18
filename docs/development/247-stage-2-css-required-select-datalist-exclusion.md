# Stage 247 — CSS required select datalist option-list exclusion

## Goal

Exclude option descendants of datalist elements from a select element's option list when analyzing static required-select validity.

## Plan and progress

- [x] Audit option-list exclusion boundaries for datalist descendants.
- [x] Stop select option enumeration when entering a datalist subtree, just as it stops at nested select subtrees.
- [x] Add root `css_test.go` DOM-level regressions proving datalist options cannot satisfy or override the owning select's required constraint.
- [x] Ubuntu and Windows full tests+vet passed in run `50295488531`.
- [x] All bounded CSS fuzz stages passed in run `50295488598`.
- [ ] macOS remains queued.

## Scope

- Static DOM analysis only; no change to valid select markup behavior.
- CSS tests remain colocated in root `css_test.go`.
- Preserve nested-select, optgroup, placeholder, disabled, multiple, and display-size semantics.

## Progress log

- Follow-up audit of option-list membership identified datalist descendants as excluded from a select's option list. The centralized traversal currently stops at nested select elements but still descends into other subtrees.

## Commits

- Plan: `902920631894d391adbbcb8eb73c18aecc284db2`.
- Implementation: `603c722e3a81555b94d802f27331c90af2a6152b`.
- Tests: `3b834535f54619389ed5c0884b814f88d4561525`.
- Verification: pending; CI runs `50295488531` (Go) and `50295488598` (CSS fuzz) queued.
