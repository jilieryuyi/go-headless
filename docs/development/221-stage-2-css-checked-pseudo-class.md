# Stage 221 — CSS :checked pseudo-class

## Goal

Support the structural form-state pseudo-class `:checked` for static HTML form state.

## Plan and progress

- [x] Audit selector pseudo-class normalization and matching.
- [x] Add root `css_test.go` tests for checked inputs, selected options, unchecked controls, unsupported elements, and case-insensitive tag names.
- [x] Normalize `:checked` as a supported pseudo-class.
- [x] Match checked input elements and selected option elements using their HTML attributes.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## Matching contract

- An `input` matches when it has a `checked` attribute.
- An `option` matches when it has a `selected` attribute.
- Other elements never match.
- Attribute presence is used as the static document state; no dynamic form-control property model is implied.
- Tests remain in root `css_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.


## Implementation update

- Added `:checked` to the supported structural pseudo-class normalization list.
- `input:checked` matches a present `checked` attribute; `option:checked` matches a present `selected` attribute.
- Other element types do not match, and empty boolean attribute values are handled by presence rather than value checks.
- Added two tests in root `css_test.go` covering checked/unchecked inputs, selected/unselected options, non-control elements, and empty boolean attributes.
- Test commit: `099bc212746f60a398a62fc706e48bba9bd1265f`.
- Implementation commit: `d4d74eb3fdd1779f9f43591d5ad623918451ae9a`.
- Exact implementation-head CI validation pending.
