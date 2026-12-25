# Stage 217 — Element attribute introspection and toggle

## Goal

Complete common attribute inspection operations and add a safe toggle operation consistent with existing attribute mutation validation.

## Plan and progress

- [x] Audit `GetAttribute`, `HasAttribute`, `SetAttribute`, and `RemoveAttribute`.
- [x] Add root `document_test.go` tests for ordered attribute names, count, toggle add/remove/force, invalid names, and invalid receivers.
- [x] Implement `AttributeNames()` and `AttributeCount()`.
- [x] Implement `ToggleAttribute(name string, force ...bool) (bool, error)`.
- [x] Preserve attribute order; toggling an existing attribute off removes it, and toggling a missing attribute on creates an empty-valued attribute.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API contract

- Attribute names are returned in stored order, lower-case for attributes managed through `SetAttribute`.
- `AttributeCount` counts all attributes, including namespaced attributes.
- `ToggleAttribute` accepts zero or one force argument; more than one is an error.
- Invalid attribute names and invalid receivers return errors without mutation.
- Without force, an existing attribute is removed and a missing attribute is added with an empty value.
- With force=true/false, the attribute is present/absent after the call; return value is final presence.
- Tests remain in root `document_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.


## Implementation update

- Added `AttributeNames()` and `AttributeCount()`.
- Added `ToggleAttribute(name string, force ...bool)` with optional force semantics.
- Attribute-name validation and receiver validation happen before mutation; more than one force argument is rejected.
- Added three tests in root `document_test.go` covering ordering/count, add/remove/force behavior, invalid names, excess force arguments, and invalid receivers.
- Test commit: `01f311e7777eff4ed737b301eb0b36cb4c3639ef`.
- Implementation commit: `4a9458666d6197186233709cfc940645628419d7`.
- Exact implementation-head Go CI run [50283621817](https://github.com/jilieryuyi/go-headless/actions/runs/50283621817): Ubuntu and Windows full tests/vet passed; macOS remains queued.
