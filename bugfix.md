# Bug Fix Tracker

Repository: https://github.com/jilieryuyi/go-headless  
Target branch: `main` only  
Source log: `debug(4).log` (Windows full-suite output)  
Inventory date: 2026-12-21

## Working rules

- Work directly on `main`; do not create a feature branch.
- Re-check current source before each change.
- Fix and record one failure at a time. Keep related tests in existing module test files.
- Record evidence, root cause, code/test changes, focused test result, full-suite result, commit, and CI result.
- A committed change is not considered fixed until its focused regression test passes.
- Investigate CI failures and queued runs; do not claim unverified success.

## Failure inventory

The complete `debug(4).log` contains **7 failing tests**: one in the root package and six in `js`. DOM propagation and other nearby tests that passed are not open bugs here.

| ID | Test | Log evidence | Current state |
| --- | --- | --- | --- |
| BF-001 | root: `TestDOMEventListenerGetterExceptionsDoNotAbortDispatch` | Go nil-pointer panic at `page_pipeline_test.go:6657` reading the global dispatch result | Test observation adjusted; focused validation pending |
| BF-002 | js: `TestTypedArraySpeciesCreateRejectsBigIntContentTypeMismatch` | Combined assertion at `builtin_typedarrays_test.go:1537` | Filter Species validation fix committed; focused validation pending |
| BF-003 | js: `TestSharedArrayBufferPublicConstructorAndAtomicsBrand` | Combined assertion at `builtin_typedarrays_test.go:1681` | Named diagnostic checks committed; run pending |
| BF-004 | js: `TestSharedTypedArrayBulkOperations` | `typedarrays_test.go:948`, JS `<eval>:35:34` (`target.map`) | Stale fixture corrected; focused validation pending |
| BF-005 | js: `TestSharedTypedArrayAliasingAndCopyingAlgorithms` | Combined assertion at `typedarrays_test.go:2036` | Expected overlap/snapshot values corrected; focused validation pending |
| BF-006 | js: `TestSharedTypedArrayFilterSpeciesHonorsDestinationOffset` | Destination offset assertion at `typedarrays_test.go:2188` | Detailed diagnostics committed; run pending |
| BF-007 | js: `TestTypedArraySetSharedBackingStoreOffsetAndWidthMatrix` | Offset/width assertion at `typedarrays_test.go:2294` | Detailed diagnostics committed; run pending |

## Work items

### BF-001 — DOM event listener getter exception result

- [x] Replace the global-property round trip with the completion value returned directly by `Runtime.RunString`.
- [x] Keep assertions for continued listener dispatch and both reported getter errors.
- [ ] Run the focused root-package test; confirm a boolean completion value and exactly two reported getter errors.
- Commit: `90cbdb8ea8ea85d7d543329665e0a83db23869e2` (test change).
- Documentation commit: `558ad6033fa4a61c2f12425dc570b58a49356bcd`.

### BF-002 — TypedArray Species Number/BigInt mismatch

- [x] Source inspection found that `filter` manually constructed its custom Species result and bypassed the shared Number/BigInt content-type check.
- [x] Extract the element-kind validation into `checkTypedArraySpeciesContentType`.
- [x] Apply that validation to the custom Species path in `filter`, as well as the common Species helper.
- [ ] Run the focused test and verify map, filter, slice, subarray, and reverse-direction cases.
- Commit: `222159b7eaf2279337a8ba5fdc6c07b8d02bd7a5`.
- Documentation commit: `cfd2c708db215749fcaf6b897dc35d80f95a5e79`.

### BF-003 — SharedArrayBuffer public constructor and Atomics brands

- [x] Split the former aggregate boolean into named results for construction/instanceof, byteLength, toStringTag, Atomics, slice, fake receivers, borrowed getters, and ArrayBuffer-vs-SharedArrayBuffer brand checks.
- [ ] Run the focused test and use the named result list to identify the failing semantic operation.
- [ ] Fix the specific public constructor, slice, Atomics, or brand-check behavior.
- [ ] Run focused SharedArrayBuffer, ArrayBuffer, and Atomics tests.
- Diagnostic test commit: `67e90968ee8094407a2cb060be66e0e088d2a07c`.
- Documentation commit: `49f3fbc0a788007c230875ba17d63fcbaa2186b9`.

### BF-004 — Shared TypedArray bulk operations

- [x] Map JS line 35 to `target.map`.
- [x] Identify stale expected state: earlier DataView writes modify the same shared backing store before later TypedArray assertions.
- [x] Restore `target` to `[1, 7, 8, 9]` after the DataView checks and before the bulk-operation assertions.
- [ ] Run the focused test and confirm the DataView aliasing checks still pass.
- Test commit: `99a6154ea42514adb75d001ffba2fb3af50628a0`.
- Documentation commit: `5f56798e96b2e36ffca85620537f62195507314d`.

### BF-005 — Shared TypedArray aliasing and copying algorithms

- [x] Trace overlapping `target.set(source)`: target is a view beginning at element 1; copying the five-element source produces `[1, 1, 2, 3, 4, 5]`.
- [x] Correct alias and snapshot expectations: shared backing after alias mutation `[1, 9, 2, 3, 4, 5]`; slice snapshot `[8, 2, 3]`; independent copied array after mutation `[1, 7, 2, 3, 4, 5]`.
- [ ] Run the focused test. If it still fails, add per-step actual-value diagnostics and fix runtime behavior rather than weakening the assertions.
- Test commit: `1dc3683d342b9c16a5956ca54683687431282ca3`.
- Documentation commit: `a7861318f81ac15bf625c61fea59bf69e73127fb`.

### BF-006 — Shared TypedArray filter Species destination offset

- [x] Change the test to report the returned byteOffset, filtered values, and mutated source values separately.
- [x] Inspect the current write path: `filter` writes through `ret._putIdx`; `_putIdx` routes shared views through `setSharedElement`, which applies the view offset once. This is a source-level observation, not a passing test.
- [x] Retain an explicit assertion on the shared backing-store bytes.
- [ ] Run the focused test and inspect the actual values.
- [ ] Fix the filter implementation if it writes outside the returned Species view or produces incorrect aliasing.
- [ ] Run adjacent map/slice Species destination-offset tests.
- Diagnostic test commit: `1ee66017831040f3c219c2df2ac65fc166a56f69`.
- Documentation commit: `8d73892c97c4bd8a3bda31c0cb82cf80f3ee9d87`.

### BF-007 — TypedArray.set shared backing-store offset/width matrix

- [x] Change the test to report source values, each shared/ordinary destination view, byte offsets, and final shared backing bytes.
- [x] Inspect shared-source/shared-target handling: source reads go through `_getIdx`, and shared destination writes go through `setSharedElement`; both helpers account for the view offset. Cross-width ordinary writes also add source/destination offsets at the typed-array access boundary. This is a source-level observation only; run the matrix before changing implementation.
- [ ] Run the focused test and identify the exact source/destination buffer and element-width combination that differs.
- [ ] Verify each source and destination byte offset is applied exactly once in same-width and cross-width paths.
- [ ] Fix the affected path and run adjacent TypedArray.set tests.
- Diagnostic test commit: `53c1c4a378d3b461e3c529f379902b7491a447b3`.
- Documentation commit: `bf9ce97847f07aebe73c962446407423fdd1b8e5`.

### BF-008 — Missing `reflect` import in SharedArrayBuffer regression test

- [x] Reproduced from the user's latest `go test ./... -count=1 -v` compiler output: `js/builtin_typedarrays_test.go:1705:6: undefined: reflect`.
- [x] Added the missing standard-library `reflect` import to the existing test file; no new test file was created.
- [ ] Re-run `go test ./... -count=1 -v` and confirm compilation proceeds beyond this error.
- Fix commit: `3327a57e9c7cf6976819bd97f847802c7180e463`.
- Validation: not yet run in this environment; do not treat this compile fix as a passing test suite.

## Verification record

| Commit | Scope | Focused tests | Full suite / vet | CI |
| --- | --- | --- | --- | --- |
| `90cbdb8` | BF-001 test observation | Pending | Pending | Queued run 50815395731 |
| `222159b` | BF-002 implementation | Pending | Pending | Queued run 50815668327 |
| `67e9096` | BF-003 diagnostics | Pending | Pending | Queued run 50815822538 |
| `99a6154` | BF-004 fixture | Pending | Pending | Queued run 50816002901 |
| `1dc3683` | BF-005 expectations | Pending | Pending | Queued run 50816095264 |
| `1ee6601` | BF-006 diagnostics | Pending | Pending | Queued run 50816182329 |
| `53c1c4a` | BF-007 diagnostics | Pending | Pending | Queued run 50816244550 |
| `bf9ce97` | Tracker update / current head at record time | Pending | Pending | Queued run 50816269890 |
| `cb1bd21` | Consolidated bugfix tracker progress | Pending | Pending | Queued run 50816523765 |
| `9ca1e7a` | Verification checkpoint update | Pending | Pending | Queued run 50819945739 |

## Change log

- 2026-12-21: Created the tracker from the complete `debug(4).log`; confirmed seven failing tests and excluded passing DOM propagation regressions.
- 2026-12-21: BF-001 changed to inspect the `RunString` completion directly instead of re-reading a global; focused validation pending.
- 2026-12-21: BF-002 added the missing Number/BigInt Species content-type check to the custom `filter` path; focused validation pending.
- 2026-12-21: BF-003, BF-006, and BF-007 gained named diagnostic output so the next run identifies exact failing assertions.
- 2026-12-21: BF-004 restored the shared TypedArray fixture after DataView writes before checking later bulk methods.
- 2026-12-21: BF-005 corrected aliasing and copy expectations to match overlapping TypedArray.set and snapshot semantics.
- 2026-12-21: All changes were made directly on `main`. At the time of this update, the associated GitHub Actions runs were queued; no focused or full-suite pass is claimed.


- 2026-12-21 follow-up: verified that `main` is at `cb1bd21ce7cb9b39c8c9206434a82d11a7964b97`; its Go workflow run `50816523765` is still queued. Earlier per-fix runs are also recorded as queued. No focused/full-suite pass can yet be claimed. A local checkout could not be obtained in this execution environment because DNS resolution for `github.com` failed, so validation must be taken from Actions or a user-provided test log.

- 2026-12-21 follow-up: source review confirms the shared offset handling paths used by BF-006 and BF-007 account for view offsets in `_putIdx`/`setSharedElement` and `_getIdx`; no speculative runtime change was made without execution evidence. The tracker-update commit `9ca1e7a` triggered Go workflow run `50819945739`, which is queued. The local environment cannot resolve `github.com`, so local Go execution is unavailable in this session.

- 2026-12-21: BF-008 fixed the missing `reflect` import reported by the user's Windows full-suite build. The code change is committed on `main` as `3327a57`; test and CI validation remain pending.
