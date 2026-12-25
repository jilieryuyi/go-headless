# Stage 316 — Required select placeholder boundaries across optgroups

## Goal

Verify that the required single-select placeholder-label rule only applies to the first option that is a direct child of the select. An empty-valued option nested in an optgroup is not the placeholder-label option, including when it becomes the implicit default after earlier disabled options are skipped.

## Plan and progress

- [x] Review `isCSSSelectPlaceholderOption` direct-parent check and `cssSelectOptions` optgroup traversal.
- [x] Add colocated tests in `css_validity_container_test.go` for implicit selection of an empty-valued option inside an enabled optgroup.
- [x] Cover a disabled direct first option followed by an enabled optgroup option with an empty value.
- [x] Assert both select and form/fieldset aggregate validity.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 317.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
