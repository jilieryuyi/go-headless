# Stage 948 — Shared TypedArray aliasing, constructors, and species paths

**Status: regression coverage committed; runtime validation and exact-head CI pending.**

## Audit and coverage

- [x] Audit `slice` and `subarray`: same-type `slice` copies shared bytes through bounded store reads/writes; `subarray` creates a view over the same buffer.
- [x] Audit `set` when either source or target uses shared storage: source values are snapshotted before destination writes, protecting overlapping views.
- [x] Audit same-type TypedArray construction from a shared source: bytes are copied into a distinct ordinary destination buffer.
- [x] Add colocated regression coverage for overlapping shared `set`, shared `subarray` aliasing, and independent `slice` / constructor copies.
- [x] Verify final shared backing bytes after copy and alias operations.
- [x] Keep tests in `js/typedarrays_test.go`.
- [ ] Run focused shared TypedArray tests, full CGO-disabled tests, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; fix failures and continue.
- [ ] Continue checking custom Species constructors, different element types, callback-driven mutation/detachment, and resizable/shared buffer lifecycle.

The code review is static and the new regression is committed but not yet executed here. Store locking does not implement ECMAScript Atomics ordering or wait/notify semantics.

Regression-test commit: `f38ccf47abd743419fcf759a187e0207e828fa75`.
