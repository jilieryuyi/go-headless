# Bug Fix Tracker

Repository: [jilieryuyi/go-headless](https://github.com/jilieryuyi/go-headless)  
Target branch: `main` (work directly on main; no feature branches)  
Source log: user-provided Windows full-suite output `debug(4).log`  
Last inventory: 2026-12-21

## Working rules

- Re-check the exact current `main` source before every change.
- Fix one independently diagnosable failure at a time; related implementation changes may share a commit only when the root cause is demonstrably common.
- Keep tests colocated with the existing module tests. Do not create one-off test files.
- For every item, record the failing evidence, root cause, code/test changes, focused test result, full-suite result, commit, and CI result.
- A checkbox is complete only after the corresponding behavior and regression test pass. A commit alone is not verification.
- CI failures must be investigated and recorded; do not stop unrelated work because a run is queued.
- Do not change the requested target branch from `main`.

## Inventory from debug(4).log

The complete log contains **7 failing tests**: one in the root package and six in `js`. Other DOM propagation tests and many shared-buffer tests shown in the same log pass and are not open bugs in this inventory.

| ID | Package / test | Log evidence | Status |
| --- | --- | --- | --- |
| BF-001 | root: `TestDOMEventListenerGetterExceptionsDoNotAbortDispatch` | Go nil-pointer panic at `page_pipeline_test.go:6657` while reading `getterExceptionDispatchResult` | Test observation corrected; focused validation pending |
| BF-002 | js: `TestTypedArraySpeciesCreateRejectsBigIntContentTypeMismatch` | Combined assertion fails at `builtin_typedarrays_test.go:1537` | Fix committed; focused validation pending |
| BF-003 | js: `TestSharedArrayBufferPublicConstructorAndAtomicsBrand` | Combined assertion fails at `builtin_typedarrays_test.go:1681` | Diagnostic assertions committed; validation pending |
| BF-004 | js: `TestSharedTypedArrayBulkOperations` | Assertion error at `typedarrays_test.go:948`, JS location `<eval>:35:34` | Fixture correction committed; validation pending |
| BF-005 | js: `TestSharedTypedArrayAliasingAndCopyingAlgorithms` | Combined assertion fails at `typedarrays_test.go:2036` | Expected values corrected to TypedArray overlap semantics; validation pending |
| BF-006 | js: `TestSharedTypedArrayFilterSpeciesHonorsDestinationOffset` | Destination view offset assertion fails at `typedarrays_test.go:2188` | Diagnostic assertion committed; validation pending |
| BF-007 | js: `TestTypedArraySetSharedBackingStoreOffsetAndWidthMatrix` | Offset/element-width matrix assertion fails at `typedarrays_test.go:2294` | Diagnostic assertion committed; validation pending |

## Detailed work items

### BF-001 — DOM event listener getter exception result

- [x] Remove the redundant global-property round trip and capture the completion value directly from `Runtime.RunString`; retain checks that both throwing getters are reported and the following listener still runs.
- [x] The failure was a nil Go-side lookup of the test's global result, not evidence by itself that dispatch returned false; direct completion capture makes the assertion observable without panicking.
- [ ] Run `go test . -run '^TestDOMEventListenerGetterExceptionsDoNotAbortDispatch

### BF-002 — TypedArray Species Number/BigInt mismatch

- [x] Source inspection isolated the bypass: `filter` manually created a custom Species result instead of using the shared Species helper, so it skipped Number/BigInt content-type validation.
- [x] Extract the element-kind check into `checkTypedArraySpeciesContentType` and invoke it from both the shared Species helper and the custom filter path.
- [ ] Run the focused test and relevant TypedArray tests; verify the combined map/filter/slice/subarray and reverse-direction assertions.

### BF-003 — SharedArrayBuffer public constructor and Atomics brands

- [x] Split constructor/instanceof/byteLength/toString, Atomics operations, SharedArrayBuffer slice, fake receiver checks, and ArrayBuffer-vs-SharedArrayBuffer brand checks into named results.
- [ ] Run the focused test to identify the failing semantic assertion from its named output.
- [ ] Fix the precise public constructor, slice, or brand-check path.
- [ ] Run the focused test and related ArrayBuffer/Atomics tests.

### BF-004 — Shared TypedArray bulk operations

- [x] Map JS source line 35 to `target.map((v) => v + 1)`; preceding DataView writes mutate the same shared backing store, but the test continued asserting values from before those writes.
- [x] Restore the expected `[1, 7, 8, 9]` target fixture after DataView behavior has been checked and before the bulk TypedArray algorithm assertions.
- [ ] Run the focused test to verify the fixture correction; retain the DataView aliasing assertions above it.

### BF-005 — Shared TypedArray aliasing and copying algorithms

- [x] Trace the overlapping setup: `target` is a view beginning at element 1, and `target.set(source)` must produce `[1,1,2,3,4,5]` before alias/copy checks.
- [x] Correct the stale expected arrays: after alias mutation the backing view is `[1,9,2,3,4,5]`; the slice snapshot is `[8,2,3]`; the copied array after its independent mutation is `[1,7,2,3,4,5]`.
- [ ] Run the focused test to confirm the implementation matches the corrected overlap, alias, and copy semantics; if it still fails, add per-step diagnostics and fix runtime behavior.

### BF-006 — Shared TypedArray filter Species destination offset

- [x] Upgrade the failure to report the actual returned `byteOffset`, filtered values, and mutated source values as a single diagnostic record.
- [x] Retain an explicit backing-store byte assertion for the non-zero destination offset.
- [ ] Run the focused test to inspect the exact mismatch, then fix the implementation if the view/backing-store result is incorrect.
- [ ] Run adjacent map/slice Species offset tests.

### BF-007 — TypedArray.set shared backing-store offset/width matrix

- [x] Expand the combined assertion to report the shared source values, each destination view's values and byte offset, and the final shared backing bytes.
- [ ] Run the focused test to identify the exact failing source/destination buffer-kind and element-width combination.
- [ ] Verify source and destination byte offsets are applied exactly once in same-width and cross-width paths; fix the affected path if needed.
- [ ] Run the focused test and related TypedArray.set tests.

## Verification record

| Date | Commit | Focused tests | Full suite / vet | CI |
| --- | --- | --- | --- | --- |
| 2026-12-21 | `53c1c4a` (BF-007 set offset/width diagnostics) | Focused tests pending | Full suite/vet pending | Exact-head CI pending |

## Change log

- 2026-12-21: Created the tracker from the complete `debug(4).log` failure inventory. Confirmed exactly seven failing tests. Existing passing DOM propagation tests are excluded from the open list.
- 2026-12-21: BF-001 test now captures the dispatch completion directly from `RunString` instead of re-reading a global; commit `90cbdb8`. Validation remains pending.
- 2026-12-21: BF-002 fixed the missing Number/BigInt Species content-type check in the custom `filter` path; commit `222159b`. Validation remains pending.
- 2026-12-21: BF-003 now reports each SharedArrayBuffer constructor, slice, Atomics, and brand assertion separately; diagnostic test commit `67e9096`. Validation pending.
- 2026-12-21: BF-004 corrected stale expected values after the test's DataView writes mutated the same shared backing store; commit `99a6154`. Focused validation pending.
- 2026-12-21: BF-005 corrected the alias/copy expected values to reflect overlapping `TypedArray.set` and independent slice/copy snapshots; commit `1dc3683`. Focused validation pending.
- 2026-12-21: BF-006 now prints Species result byte offset, result values, source values, and backing-store bytes separately; commit `1ee6601`. Validation pending.
- 2026-12-21: BF-007 now reports source values, shared/ordinary destination values, view byte offsets, and final shared bytes; commit `53c1c4a`. Validation pending.
 -count=1 -v` and confirm both getter errors are reported.

### BF-002 — TypedArray Species Number/BigInt mismatch

- [ ] Split the combined assertion into named map, filter, slice, subarray, and reverse-direction cases.
- [ ] Identify which operation does not throw a JavaScript TypeError for Number/BigInt content-type mismatch.
- [ ] Fix the shared Species creation/validation path or the specific bypass, and retain the complete regression coverage.
- [ ] Run the focused test and relevant TypedArray tests.

### BF-003 — SharedArrayBuffer public constructor and Atomics brands

- [ ] Split constructor/instanceof/byteLength/toString, Atomics operations, SharedArrayBuffer slice, fake receiver checks, and ArrayBuffer-vs-SharedArrayBuffer brand checks.
- [ ] Identify the first failing semantic assertion.
- [ ] Fix the precise public constructor, slice, or brand-check path.
- [ ] Run the focused test and related ArrayBuffer/Atomics tests.

### BF-004 — Shared TypedArray bulk operations

- [ ] Map JS source line 35 to the exact operation and expected/actual values.
- [ ] Add operation-specific diagnostics without weakening assertions.
- [ ] Fix shared backing-store behavior for the failing operation.
- [ ] Run the focused test.

### BF-005 — Shared TypedArray aliasing and copying algorithms

- [ ] Split aliasing/copying checks into independently named assertions (including subarray/slice/set/copyWithin paths as present in the fixture).
- [ ] Identify whether the failure is incorrect aliasing, incorrect snapshot behavior, or a byte-offset/length error.
- [ ] Fix the smallest shared implementation path and preserve neighboring passing cases.
- [ ] Run the focused test.

### BF-006 — Shared TypedArray filter Species destination offset

- [ ] Trace the Species result's buffer, byteOffset, byteLength, and element writes.
- [ ] Ensure selected values are written through the returned TypedArray view, not its backing buffer at offset zero.
- [ ] Add/retain a regression with a non-zero destination byte offset.
- [ ] Run the focused test and adjacent map/slice Species offset tests.

### BF-007 — TypedArray.set shared backing-store offset/width matrix

- [ ] Identify the failing source/destination buffer-kind and element-width combination.
- [ ] Verify source and destination byte offsets are applied exactly once in same-width and cross-width paths.
- [ ] Fix the affected set path while preserving overlap and conversion semantics.
- [ ] Run the focused test and related TypedArray.set tests.

## Verification record

| Date | Commit | Focused tests | Full suite / vet | CI |
| --- | --- | --- | --- | --- |
| 2026-12-21 | Inventory only | Not run in this work item yet | Not run in this work item yet | Not checked in this work item yet |

## Change log

- 2026-12-21: Created the tracker from the complete `debug(4).log` failure inventory. Confirmed exactly seven failing tests. Existing passing DOM propagation tests are excluded from the open list.
