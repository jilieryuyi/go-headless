# Stage 215 — Element tree navigation and mutation

## Goal

Complete the core element-to-element tree operations on top of the existing HTML node tree, with explicit validation and safe reparenting.

## Plan and progress

- [x] Audit the existing Element wrapper and x/net/html node ownership semantics.
- [ ] Add colocated root `document_test.go` tests for parent/child/sibling navigation, append/prepend, replacement, removal, reparenting, and cycle rejection.
- [ ] Implement `ParentElement`, `Children`, `FirstElementChild`, `LastElementChild`, `NextElementSibling`, and `PreviousElementSibling`.
- [ ] Implement `AppendChild`, `PrependChild`, `ReplaceChild`, and `Remove`.
- [ ] Reject invalid receivers, non-direct replacement targets, and operations that would create ancestor cycles.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API contract

- Navigation methods expose element nodes only; text and comment nodes are skipped.
- `Children` returns a fresh slice in document order.
- Append/prepend move an existing child from its current parent; appending/prepending a child already in the target parent repositions it.
- ReplaceChild requires oldChild to be a direct child; newChild may be moved from another parent.
- An element cannot be inserted into itself or one of its descendants.
- Remove detaches the element; removing an already detached element is a no-op.
- Mutating operations return errors for invalid receivers/arguments and never panic.
- All DOM tests remain in root `document_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
