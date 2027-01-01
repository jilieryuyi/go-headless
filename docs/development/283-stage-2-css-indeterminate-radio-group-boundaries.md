# Stage 283 — Indeterminate pseudo-class and radio-group boundaries

## Goal

Lock down statically observable `:indeterminate` behavior for progress elements and radio groups. Verify radio grouping by non-empty name, tree root, and form owner, including explicit `form` association.

## Plan and progress

- [x] Audit `matchesCSSStructuralPseudo`, `isCSSRadioGroupIndeterminate`, and `cssRadioFormOwner`.
- [x] Add colocated regression coverage in `css_checked_state_test.go`.
- [x] Cover progress value-attribute presence versus absence.
- [x] Cover unchecked/checked radios, empty names, missing names, and non-radio controls.
- [x] Cover same-name radios separated by form owner, including explicit `form` attributes and ownerless controls.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head CI on Linux, macOS, and Windows.

## Scope notes

This stage covers static parsed markup only. Checkbox indeterminacy depends on runtime IDL state and is intentionally not inferred from static attributes. No changes to selector semantics are planned unless regression tests expose a concrete defect.

## Status

- Regression tests committed; CI validation pending.

Test commit: [28ad7aa9b0c2096590c9cfab54383e4ada4b734e](https://github.com/jilieryuyi/go-headless/commit/28ad7aa9b0c2096590c9cfab54383e4ada4b734e).

## CI update

- [x] Exact test commit [28ad7aa9b0c2096590c9cfab54383e4ada4b734e](https://github.com/jilieryuyi/go-headless/commit/28ad7aa9b0c2096590c9cfab54383e4ada4b734e), run [50308218676](https://github.com/jilieryuyi/go-headless/actions/runs/50308218676): Ubuntu and Windows full tests and vet passed.
- [ ] macOS full tests and vet remain queued at last check.
