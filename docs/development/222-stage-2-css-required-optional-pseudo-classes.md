# Stage 222 — CSS :required and :optional pseudo-classes

## Goal

Support the static required/optional state of the core HTML form controls.

## Plan and progress

- [x] Audit the existing structural pseudo-class normalization and matching.
- [ ] Add root `css_test.go` tests for required controls, optional controls, unsupported elements, and empty boolean attributes.
- [ ] Normalize `:required` and `:optional` as supported pseudo-classes.
- [ ] Match `input`, `select`, and `textarea` based on the presence of the `required` attribute.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## Matching contract

- `:required` matches `input`, `select`, and `textarea` elements with a `required` attribute.
- `:optional` matches those same control types without a `required` attribute.
- Other elements never match either pseudo-class.
- The implementation models static HTML attributes only; it does not infer runtime form validity or disabled/readonly state.
- Tests remain in root `css_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
