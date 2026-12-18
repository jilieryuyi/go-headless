# Stage 249 — CSS required select implicit selection in optgroups

## Goal

Protect the required-select implicit default-selection behavior for options nested in optgroups, including empty-valued and disabled-group first options. Placeholder-label detection must remain limited to the first option child of the select itself; an option inside an optgroup is not the select's placeholder-label option.

## Plan and progress

- [ ] Audit implicit selection when the first option in tree order is inside an optgroup.
- [ ] Add colocated root `css_test.go` regressions for an empty-valued first option inside an enabled optgroup and a disabled optgroup.
- [ ] Add coverage that a later direct empty option is not incorrectly treated as placeholder when an optgroup option precedes it.
- [ ] Run full tests, vet, cross-platform CI, and bounded CSS fuzz; continue regardless of CI failures.

## Scope

- Required single-select validity only.
- Preserve direct-child placeholder-label option rules and disabled/selectedness separation.
- CSS tests remain in root `css_test.go`.

## Progress log

- Review confirmed the implicit first-option algorithm uses flattened option order while placeholder detection intentionally checks direct select children. This distinction needs explicit regression coverage for optgroup-first markup.

## Commits

- Plan: pending.
- Tests: pending.
- Verification: pending.
