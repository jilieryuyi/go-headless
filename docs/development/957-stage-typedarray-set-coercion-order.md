# Stage 957 — TypedArray.set source conversion ordering

## Scope

Audit TypedArray bulk-copy entry points and the ordering of source/offset conversion in TypedArray.prototype.set.

## Findings and changes

- [x] Compare the method algorithm with the current ECMAScript indexed-collections specification.
- [x] Fix TypedArray.prototype.set so offset coercion and negative-offset validation happen before non-TypedArray source ToObject conversion.
- [x] Preserve the typed-array-source path, including target/source detached-buffer checks, content-type validation, overlap snapshots, and shared-store handling.
- [x] Add a colocated regression test where a null source throws only after the offset object's valueOf has run.
- [x] Keep the test in js/typedarrays_test.go; no new test file.
- [ ] Run focused/full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; repair failures and continue.

## Validation status

The implementation and regression test are committed. Automated Go test and cross-platform CI results are pending; this stage is not marked fully validated until those checks complete.

Implementation: 18fc8fcc99b95cd4e8e4cfc10960ac1e200cfb02.
Regression: a704984ffada524b51a8422c9cd83a5f8b473d97.
