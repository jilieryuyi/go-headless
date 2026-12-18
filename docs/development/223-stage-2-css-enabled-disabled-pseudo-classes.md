# Stage 223 — CSS :enabled and :disabled pseudo-classes

## Goal

Add bounded static matching for enabled and disabled HTML form controls.

## Plan and progress

- [x] Audit the existing form-control pseudo-class normalization and matching path.
- [x] Add colocated root `css_test.go` coverage for supported control types, both states, unsupported elements, and empty boolean attributes.
- [x] Normalize `:enabled` and `:disabled` as supported pseudo-classes.
- [x] Match the direct presence or absence of the `disabled` attribute on supported controls.
- [ ] Run focused/full tests, vet, and cross-platform CI for the exact implementation head.

## Matching contract and limitations

- Supported elements: `button`, `fieldset`, `input`, `optgroup`, `option`, `select`, and `textarea`.
- The current bounded implementation uses the element's own `disabled` attribute.
- Disabled-state inheritance from a disabled `fieldset` (including the first-`legend` exception), and propagation from disabled `select` / `optgroup` ancestors to options, are not implemented yet.
- This is static HTML attribute matching; it does not model script-driven form state.
- All CSS selector regression tests remain together in root `css_test.go`.

## Verification

- Implementation commit: pending.
- Exact-head CI: pending. CI failures or queue delays do not block the next planned increment, but remain recorded until investigated.
