# Stage 221 — CSS :checked pseudo-class

## Goal

Support the structural form-state pseudo-class `:checked` for static HTML form state.

## Plan and progress

- [x] Audit selector pseudo-class normalization and matching.
- [ ] Add root `css_test.go` tests for checked inputs, selected options, unchecked controls, unsupported elements, and case-insensitive tag names.
- [ ] Normalize `:checked` as a supported pseudo-class.
- [ ] Match checked input elements and selected option elements using their HTML attributes.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## Matching contract

- An `input` matches when it has a `checked` attribute.
- An `option` matches when it has a `selected` attribute.
- Other elements never match.
- Attribute presence is used as the static document state; no dynamic form-control property model is implied.
- Tests remain in root `css_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
