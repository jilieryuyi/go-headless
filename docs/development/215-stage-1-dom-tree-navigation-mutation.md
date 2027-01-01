# Stage 215 — Element tree navigation and mutation

## Goal

Complete the core element-to-element tree operations on top of the existing HTML node tree, with explicit validation and safe reparenting.

## Plan and progress

- [x] Audit the existing Element wrapper and x/net/html node ownership semantics.
- [x] Add colocated root `document_test.go` tests for parent/child/sibling navigation, append/prepend, replacement, removal, reparenting, and cycle rejection.
- [x] Implement `ParentElement`, `Children`, `FirstElementChild`, `LastElementChild`, `NextElementSibling`, and `PreviousElementSibling`.
- [x] Implement `AppendChild`, `PrependChild`, `ReplaceChild`, and `Remove`.
- [x] Reject invalid receivers, non-direct replacement targets, and operations that would create ancestor cycles.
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


## Implementation update

- Added element-only parent, child, and sibling navigation methods.
- Added safe `AppendChild`, `PrependChild`, `ReplaceChild`, and `Remove`.
- Existing children are detached before re-insertion, supporting moves within and between parents.
- Replacement validates that the old child is direct; insertion rejects self/ancestor cycles.
- Added four focused tests in root `document_test.go`, including text-node skipping, reparenting, sibling ordering, replacement, detached removal, and cycle protection.
- Test commit: `e46ae8359a8e68346433de7a63cb13b9289cd8dc`.
- Implementation commit: `ecb907cb6b57d753ed1f864b3c7893a2ad8a89fd`.
- Initial CI run [50282854199](https://github.com/jilieryuyi/go-headless/actions/runs/50282854199) failed because tests compared wrapper pointers even though navigation correctly returns fresh wrappers around the same node; implementation behavior was not the cause.
- Updated tests to compare underlying node identity (commits `54ec04e27bf5ad810a80e0f5d45c5a92e22cbb9c` and `8cf82804e75ecd3488b11843efd9a604b286c6cc`); the second correction covered all navigation accessors. Exact-fix Go CI run [50283317511](https://github.com/jilieryuyi/go-headless/actions/runs/50283317511): Ubuntu tests/vet passed; Windows tests/vet passed (job cleanup was finishing at last check); macOS remains queued.
