# Stage 947 — Shared TypedArray ordering and copying algorithms

**Status: colocated regression test committed; runtime validation and exact-head CI pending.**

## Audit and coverage

- [x] Inspect `builtin_typedarrays.go` for direct typed-slice access in TypedArray prototype algorithms.
- [x] Confirm `copyWithin`, `fill`, `reverse`, and shared-source/destination `set` have explicit shared-store paths.
- [x] Confirm `sort` snapshots source values into a fresh ordinary TypedArray before comparator execution and writes the sorted snapshot back through indexed writes.
- [x] Confirm `toSorted` reads shared source values through indexed accessors and sorts a fresh result.
- [x] Add a colocated regression covering shared `sort`, `reverse`, `toSorted`, `toReversed`, and `with`, and verify the final shared bytes.
- [x] Keep tests in `js/typedarrays_test.go`.
- [ ] Run focused shared TypedArray tests, full CGO-disabled tests, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; fix failures and continue.
- [ ] Continue auditing constructor/species and callback mutation semantics, especially cross-view aliasing and buffer detachment.

The audit found several legacy slice operations, but the inspected occurrences were guarded by non-shared branches. This is a static review, not proof of full specification conformance or Atomics semantics.

Regression-test commit: `aebf76add5056579c9550b6a1b79ba1825630c87`.
