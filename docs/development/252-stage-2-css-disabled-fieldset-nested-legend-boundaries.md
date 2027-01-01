# Stage 252 — CSS disabled fieldset nested legend boundaries

## Goal

Strengthen regression coverage for the interaction between nested disabled fieldsets and the first-legend exemption. The exemption belongs to the fieldset whose first legend contains the control; it must not erase a nested fieldset's own disabled state, nor exempt a nested legend from an outer disabled fieldset.

## Plan and progress

- [x] Inspect the existing `isCSSDisabledByFieldset` ancestor walk and current first-legend tests.
- [x] Add focused regression coverage in a dedicated root-level CSS test file, colocated with the CSS implementation.
- [ ] Run the focused test and full `CGO_ENABLED=0 go test ./...`.
- [ ] Run `CGO_ENABLED=0 go vet ./...` and cross-platform Actions validation.
- [ ] Record exact-head CI outcomes; failures or queued jobs do not block subsequent stages.

## Cases covered

- A control in the outer disabled fieldset's first legend remains enabled.
- A control in a nested disabled fieldset's own first legend remains enabled when the nested fieldset is itself inside the outer first legend.
- A control outside the nested fieldset's first legend remains disabled by that nested fieldset.
- A nested first-legend control outside the outer first legend remains disabled by the outer fieldset.

## Files

- `css_fieldset_test.go`: dedicated regression tests for fieldset disabled-state boundaries.

## Verification

- Local execution: not available in this GitHub-only editing session; tests are committed as pending validation.
- CI: pending after commit.

## Progress log

- Audited the existing fieldset disabledness helper and tests. The helper independently evaluates each disabled fieldset ancestor and computes the first-legend branch relative to that ancestor. This stage locks down the nested interaction so future refactors cannot accidentally treat the exemption as global.

## Status

- Regression test added; execution and CI validation pending.
