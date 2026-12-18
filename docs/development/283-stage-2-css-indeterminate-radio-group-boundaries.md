# Stage 283 — Indeterminate pseudo-class and radio-group boundaries

## Goal

Lock down statically observable `:indeterminate` behavior for progress elements and radio groups. Verify radio grouping by non-empty name, tree root, and form owner, including explicit `form` association.

## Plan and progress

- [x] Audit `matchesCSSStructuralPseudo`, `isCSSRadioGroupIndeterminate`, and `cssRadioFormOwner`.
- [ ] Add colocated regression coverage in `css_checked_state_test.go`.
- [ ] Cover progress value-attribute presence versus absence.
- [ ] Cover unchecked/checked radios, empty names, missing names, and non-radio controls.
- [ ] Cover same-name radios separated by form owner, including explicit `form` attributes and ownerless controls.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head CI on Linux, macOS, and Windows.

## Scope notes

This stage covers static parsed markup only. Checkbox indeterminacy depends on runtime IDL state and is intentionally not inferred from static attributes. No changes to selector semantics are planned unless regression tests expose a concrete defect.

## Status

- Plan recorded; regression tests pending.
