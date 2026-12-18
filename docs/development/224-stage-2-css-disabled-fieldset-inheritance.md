# Stage 224 — CSS disabled fieldset inheritance

## Goal

Implement disabled-state propagation from an ancestor `fieldset[disabled]`, including the first direct `legend` child exception.

## Plan and progress

- [x] Audit the Stage 223 direct-attribute matcher and identify supported controls affected by disabled fieldsets.
- [x] Add colocated `css_test.go` coverage for descendants, nested descendants, nested content in the first legend, later legends, and controls outside the fieldset.
- [x] Implement ancestor fieldset disabled-state propagation.
- [x] Exempt descendants of the first direct legend element child.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Scope

- Inherited fieldset disabledness is applied to button, input, select, and textarea controls.
- The fieldset's own `disabled` attribute remains handled directly.
- Option/optgroup inheritance and propagation are tracked separately in Stage 225.
- All CSS regression tests remain in root `css_test.go`.

## Verification

- Implementation and test commits: pending.
- CI: pending. CI delays or failures do not block the next independent stage.
