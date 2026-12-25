# Stage 956 — TypedArray Species constructor detachment side effects

## Scope

Audit the interaction between TypedArray prototype algorithms, custom Symbol.species constructors, and ArrayBuffer detachment. Keep regression coverage colocated in js/typedarrays_test.go.

## Findings and coverage

- [x] Verify map creates its Species result before callbacks; cover a Species constructor that detaches the source and callbacks that subsequently observe detached integer-indexed elements as undefined.
- [x] Verify filter captures selected element bytes before Species construction; cover source detachment during the custom Species constructor while preserving the captured result.
- [x] Verify slice rejects a source detached by Species construction when it must copy non-empty content.
- [x] Verify subarray returns the independent TypedArray supplied by a custom Species constructor even when that constructor detaches the original source buffer.
- [x] Keep all four cases in the existing TypedArray test file; no additional test file created.
- [ ] Run focused and full Go tests, race detector, and vet.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; repair any failures and continue.

## Implementation decision

The audit did not establish a runtime defect in these four paths, so this stage adds regression coverage without changing runtime behavior. Test execution and cross-platform CI remain pending; do not mark the stage fully validated until those checks complete.

Regression-test commit: c1bf36f5b241a527a87482a12f75e5eb021c5009.
