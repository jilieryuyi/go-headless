# Stage 249 — CSS required select implicit selection in optgroups

## Goal

Protect the required-select implicit default-selection behavior for options nested in optgroups, including empty-valued and disabled-group first options. Placeholder-label detection must remain limited to the first option child of the select itself; an option inside an optgroup is not the select's placeholder-label option.

## Plan and progress

- [x] Audit implicit selection when the first option in tree order is inside an optgroup.
- [x] Add colocated root `css_test.go` regressions for an empty-valued first option inside an enabled optgroup and a disabled optgroup.
- [x] Verify the first direct option remains the placeholder-label option even when an optgroup appears earlier in tree order.
- [x] Ubuntu full tests+vet passed in run `50296224037`.
- [x] Windows tests+vet passed in run `50296224037`.
- [ ] macOS remains queued.
- [ ] Bounded CSS fuzz run `50296224210` is in progress.

## Scope

- Required single-select validity only.
- Preserve direct-child placeholder-label option rules and disabled/selectedness separation.
- CSS tests remain in root `css_test.go`.

## Progress log

- Review confirmed the implicit first-option algorithm uses flattened option order while placeholder detection intentionally checks direct select children. This distinction needs explicit regression coverage for optgroup-first markup.

## Commits

- Plan: `21d797c3a3b17088be908567a2a0c41482c5fd02`.
- Tests: `bdca428e51651916cd8072aa5574db05ccfea727`.
- Verification: CI pending.
