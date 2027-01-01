# Stage 945m — ArrayBuffer detach and view lifecycle audit

## Scope

Verify the observable state of ArrayBuffer-backed TypedArray and DataView objects after detachment, and continue the pre-SharedArrayBuffer lifecycle audit.

## Changes

- Added `TestArrayBufferDetachViewLifecycle` to the existing `js/typedarrays_test.go`.
- The test checks normal view metadata before detachment; after detachment it verifies ArrayBuffer byteLength and TypedArray length/byteLength/byteOffset become zero, indexed TypedArray access is unavailable, the views retain their buffer identity, and DataView metadata/data access throws TypeError.

## Verification

- Regression test commit: `3647606622b38154ff864158ae69ffba902fa3e0`.
- Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI are still pending. The latest observed GitHub Actions run is queued on Ubuntu, Windows, and macOS; queued is not a pass.

## Remaining work

- Run the new focused lifecycle regression and broader Go validation.
- Continue auditing direct storage and view arithmetic.
- Do not mark the SharedArrayBuffer/Atomics prerequisites complete until CI and local validation are confirmed.

## Follow-up: host export after detachment

The audit found that the ordinary TypedArray Go export path could expose the old typed Go slice after the backing ArrayBuffer was detached. The ArrayBuffer clears its own data field, but the view's internal typed slice may retain the old storage.

- Fixed `typedArrayObject.export` to return a zero-length slice of the correct element type when the backing buffer is detached.
- Added `TestDetachedTypedArrayExportDoesNotExposeBackingBytes` in the existing `js/typedarrays_test.go`, using a non-zero-offset view to ensure the stale slice cannot escape.
- Implementation commit: `8c2a5a3b9e780a707c637f065da44c6891a6ee88`.
- Regression test commit: `039c8255280988620e64301ab1bdb39c0466558b`.
- Runtime tests and CI remain pending; this is not yet marked verified.

## Follow-up: ExportTo after detachment

A second host-facing path, `exportToArrayOrSlice`, bypassed the guard previously added to `typedArrayObject.export`. The TypedArray and DataView implementations now reject stale storage on the byte-slice export path by returning an empty byte slice after detachment.

- Added detached checks to TypedArray and DataView `exportToArrayOrSlice`.
- Added `TestDetachedViewExportToBytesDoesNotExposeBackingBytes` to the existing test file, covering both view kinds and non-zero offsets.
- Implementation commit: `a375ecbdd3d7cf87cf004b2d1f3f8b1823e3396a`.
- Regression test commit: `20a658a67967d29a8d4cd3c1ecd2feb3eaa29472`.
- Runtime execution and CI verification remain pending.

### Stage 945m follow-up — detachment during argument coercion

- [x] Re-audit confirmed `copyWithin` already rechecks detachment after converting target/start/end arguments and immediately before backing-store access.
- [x] Re-audit confirmed `set` checks detachment after converting the target offset; array-like element reads also use integer-index validity checks before writes.
- [x] Added `TestTypedArrayMethodsRecheckDetachedBufferAfterArgumentCoercion` to the existing `js/typedarrays_test.go`, covering detachment triggered by user-defined `valueOf` for both `copyWithin` and `set`.
- [ ] Execute tests and wait for CI; this test-only commit does not change runtime behavior.

Regression-test commit: `34c3dfaea861443405751c932d78ee271b15d699`.

### Stage 945m follow-up — DataView setter coercion ordering

- [x] Audited all ten DataView setter entry points (setInt*, setUint*, setFloat*, and setBigInt*).
- [x] Rechecked the setter order against the current ECMAScript SetViewValue algorithm: ToIndex, then ToNumber/ToBigInt, then detached-buffer validation.
- [x] Removed the premature detached-buffer check that had been inserted before value coercion; the original post-coercion validation in `getIdxAndByteOrder` is retained.
- [x] Replaced the regression test with `TestDataViewSettersCheckDetachedBufferAfterValueCoercion` in the existing `js/typedarrays_test.go`; all ten setters detach the buffer from `valueOf`, and verify conversion happens before the required TypeError.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending. The latest main-branch Actions run is queued; no verification pass is claimed.

Correction commit: `de4ec0fc14ecaec5f8b7cf85ff3771c0d90ef8c5`.
Regression-test correction: `04d35fc71d4cfef7fec8b7783a908a958b5a1bcf`.

The earlier intermediate implementation and test commits (`129b9bc`, `6ed6cf2`, `724858a`) were superseded by this specification-aligned correction.

### Stage 945m follow-up — TypedArray sort comparator detachment (superseded)

- [x] Initial audit found that sorting directly against the source backing store could become unsafe if comparator code detached the buffer.
- [x] The initial attempted fix to throw TypeError after detachment was superseded after rechecking the current specification. See the correction section below; do not treat the earlier throw behavior as normative.
- [x] The regression test was replaced with snapshot-semantics coverage.

Superseded implementation commit: `dd03a489eda1421f5b7b990ed3b6989935028b51`.
Superseded test commits: `4a2693e2d6e41508c54e7a45a100f0f6a80b2c22`, `d76ec3237a513603b684b04faf960ff9e0ce6156`.

### Stage 945m correction — TypedArray sort snapshot semantics

- [x] Rechecked the current living ECMAScript algorithm: `TypedArray.prototype.sort` obtains `sortedList` through `SortIndexedProperties`, then writes values back with integer-indexed `Set`. `CompareTypedArrayElements` does not require a detached-buffer TypeError after comparator execution.
- [x] Corrected the earlier follow-up that incorrectly made comparator-triggered detachment throw. The prior throw-specific regression test is replaced.
- [x] Sort now copies the source elements into a same-type temporary TypedArray before invoking comparator code, sorts only that snapshot, and writes the result back through `_putIdx`; detached-source indexed writes are ignored safely.
- [x] Regression test `TestTypedArraySortUsesSnapshotWhenComparatorDetachesBuffer` covers detachment in both comparator execution and comparator-result `valueOf`, and checks that comparison continues from the snapshot without throwing.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending. No verification pass is claimed.

Correction implementation commit: `630ee2e6e8e558f70b4a0ab5d6cc4522e8126d72`.
Regression test commit: `dfb888e5472c6f6dbf1d44d7f377a3bbb54fd450`.

### Stage 945m follow-up — callback iteration after detachment

- [x] Audited `map`, `filter`, `forEach`, `every`, `some`, `find`, `findIndex`, `findLast`, `findLastIndex`, `reduce`, and `reduceRight` against integer-indexed property reads. After callback-triggered detachment, later indexed Gets produce `undefined`; methods continue according to their normal iteration and short-circuit rules.
- [x] Confirmed the existing loops guard subsequent element reads with `isValidIntegerIndex` (or equivalent raw-element handling) and do not dereference detached backing bytes.
- [x] Added `TestTypedArrayCallbacksObserveUndefinedAfterBufferDetachment` to the existing `js/typedarrays_test.go`, covering `map` and `forEach` with detachment during the first callback.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending.

Regression-test commit: `02f78464266cacb1d54028c79f055fe0d181484c`.

### Stage 945m follow-up — offset-aware toSorted snapshot

- [x] Found that the non-shared fast path in `TypedArray.prototype.toSorted` copied from the beginning of the backing store instead of the view's byte offset and byte length.
- [x] Fixed the copy range to `ta.offset * ta.elemSize` through exactly `ta.length * ta.elemSize` bytes; shared-buffer path continues to snapshot indexed values.
- [x] Added `TestTypedArrayToSortedCopiesOffsetViewRange` to the existing `js/typedarrays_test.go`, checking sorted output, unchanged source view, and unchanged prefix/suffix outside the view.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending.

Implementation commit: `652f0a9c40a4f72c727adce0bc92fce9742298da`.
Regression-test commit: `d22c1ae6837d59e9dffc74187acfdb82399574f5`.

### Stage 945m follow-up — cross-element-size TypedArray.set overlap

- [x] Rechecked the ES2026 `SetTypedArrayFromTypedArray` algorithm: same-buffer source data must be cloned before conversion/writes; same-type transfers must preserve source bit encodings.
- [x] Replaced the different-element-size pointer-ordering copy logic with a source-value snapshot followed by typed writes. Same-type non-shared transfers retain the byte-copy path so NaN payloads and other bit patterns are preserved.
- [x] Added `TestTypedArraySetSnapshotsOverlappingDifferentElementSizes` to the existing typed-array test file, covering both Uint16-to-Uint8 and Uint8-to-Uint16 overlapping views with nonzero offsets.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending.
  
Implementation commit: `4aef9a9ad0751dcdc41def4e235f5778bb218a99`.
Regression-test commit: `35c0f919da63b4404ab521d56c88740dd8748080`.

### Stage 945m follow-up — subarray validation order

- [x] Rechecked `TypedArray.prototype.subarray`: the receiver must be validated before coercing `begin` or `end`. The implementation previously performed index coercion before checking whether the backing buffer was detached.
- [x] Added `ensureNotDetached(true)` before reading length and coercing indices, matching the ValidateTypedArray-first ordering.
- [x] Added `TestTypedArraySubarrayValidatesDetachedBufferBeforeIndexCoercion` to the existing `js/typedarrays_test.go`; it detaches the source and verifies the begin object's `valueOf` is not invoked.
- [x] Re-inspected the shared-buffer branch of `toSorted`; it already reads from the source view (`ta._getIdx`) and requires no change.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending.

Implementation commit: `8d1785f1215632e0e583d9adf94064034741b7d9`.
Regression-test commit: `6e52ad917f4b9b911be7d37aab010fc6b16181e5`.

### Stage 945m follow-up — offset-view toReversed writes

- [x] Audited `TypedArray.prototype.toReversed` against the indexed Get/Set algorithm: each reversed element must be written at result index `k`, independent of the source view's byte offset.
- [x] Fixed the result write to use `a._putIdx(k, fromValue)`; the old code incorrectly used `ta.offset + k`, leaking the source view's offset into the newly allocated result.
- [x] Added `TestTypedArrayToReversedCopiesOffsetView` to the existing `js/typedarrays_test.go`, covering a nonzero-offset Uint16Array subview and verifying both result and source remain correct.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending.

Implementation commit: `523b2ccd7d4b04a9e1aaee8d105798bdd379f3f4`.
Regression-test commit: `3aa93bf65842067d4b9d694d861a945f67c13553`.

### Stage 945m follow-up — TypedArray.with coercion ordering

- [x] Compared `TypedArray.prototype.with` with the current specification: convert the index, convert the replacement value with ToNumber/ToBigInt, then test `IsValidIntegerIndex`.
- [x] Moved the index-validity check after replacement-value coercion. A user-defined `valueOf()` can detach the backing buffer; the post-coercion validity check must then reject the now-invalid index with RangeError.
- [x] Added `TestTypedArrayWithChecksIndexAfterValueCoercion` to the existing `js/typedarrays_test.go`, asserting the coercion runs and detachment causes RangeError.
- [x] Reviewed `TypedArray.prototype.slice` against the current algorithm. Its post-species `ensureNotDetached` check covers detachment in this implementation, but the codebase currently has no Resizable ArrayBuffer implementation, so the specification's post-species bounds recalculation cannot yet be exercised. Track this with the broader RAB implementation/audit rather than claiming slice fully supports resize semantics.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending.

Implementation commit: `cf252ebeb9c1af048b03d745fd6f358f6e75641e`.
Regression-test commit: `890964d7af0f3b50e9bd599332c6820f8f0e091a`.

### Stage 945m follow-up — copyWithin target-view boundary

- [x] Compared `TypedArray.prototype.copyWithin` with the current specification: the byte-copy count is clamped to `min(endIndex - startIndex, viewLength - targetIndex)`.
- [x] Fixed the implementation to clamp the element count to the remaining elements in the target TypedArray view before computing the byte count. This prevents writes from spilling into adjacent views that share the same backing buffer.
- [x] Added `TestTypedArrayCopyWithinDoesNotWritePastViewBounds` to the existing `js/typedarrays_test.go`; it checks both ArrayBuffer and SharedArrayBuffer using a nonzero-offset view and verifies the adjacent suffix remains unchanged.
- [ ] Focused tests, full CGO-disabled tests, race tests, vet, and exact-head CI remain pending.

Implementation commits: `823b652afba316fa153aee81f5fdc0cb59a2942d`, `9cc3cbc7f7ccc0a32322c3e89a17a63616547f1d`.
Regression-test commit: `d7378641e0413384af1c1a4e621a638fa1e5096c`.

### Stage 945m follow-up — overlapping TypedArray.copyWithin on offset views

- [x] Add a regression test for both forward- and reverse-overlapping copies on a non-zero-offset `Uint16Array` view.
- [x] Exercise the same assertions against ordinary `ArrayBuffer` and `SharedArrayBuffer`, checking prefix/suffix sentinels to detect writes outside the view.
- [x] Keep the coverage in the existing `js/typedarrays_test.go`; no new test file.
- [ ] Execute the focused test and full CGO-disabled test suite; run race tests and vet.
- [ ] Confirm exact-head GitHub Actions on Linux, macOS, and Windows; repair any failures without stopping subsequent development.

Regression-test commit: `05ddce7074382c2fee9f366c73e9e40b3b10b613`.


### Stage 945n follow-up — shared toSorted offset view

- [x] Added `TestSharedTypedArrayToSortedCopiesOffsetViewRange` to the existing `js/typedarrays_test.go`.
- [x] Exercise `TypedArray.prototype.toSorted` with a shared backing store and non-zero view offset; verify sorted output and source preservation.
- [ ] Focused/full tests, race, vet, and exact-head CI remain pending.

Regression-test commit: `6cae7d10efc533343f0d3b11a82da900aab6dcd4`.


### Stage 945n follow-up — shared byte-store concurrent snapshot consistency

- [x] Add a concurrent reader/writer regression test to the existing `js/typedarrays_test.go` (no additional test file).
- [x] Repeatedly write two distinct 64-byte patterns while reading snapshots; reject any mixed/torn observation.
- [ ] Run focused test, full CGO-disabled suite, `go test -race`, and `go vet`; fix failures.
- [ ] Confirm latest-head CI on Linux, Windows, and macOS; queued runs are not treated as passes.

Regression-test commit: `36a8ba24f0f662d45ed87583a711c8fc8750fd3f`.

### Stage 945n follow-up — zero-length and overflow-safe shared-store bounds

- [x] Add regression coverage for zero-length reads/writes exactly at the backing-store end.
- [x] Verify negative, beyond-end, and maximum-int offsets are rejected for empty accesses without integer overflow.
- [x] Keep the regression in the existing `js/typedarrays_test.go` module test file.
- [ ] Run focused tests, full CGO-disabled suite, race, and vet; resolve failures.
- [ ] Confirm latest-head Actions completion across supported operating systems.

Regression-test commit: `c21754e73af6bd9b0c08aef7a3348931c5dbff6c`.

### Stage 945n follow-up — shared DataView multi-byte concurrency

- [x] Audit DataView integer, floating-point, and BigInt accessors: multi-byte operations route through bounded `readBytes`/`writeBytes` calls.
- [x] Add a cross-Runtime regression test that races 64-bit DataView writes and reads against the same shared store and rejects torn values.
- [x] Keep the test with the existing TypedArray/DataView builtin test module.
- [ ] Run focused DataView tests, full CGO-disabled suite, race, and vet; resolve failures.
- [ ] Confirm latest-head Actions completion across supported operating systems.

Regression-test commit: `0412cdfda19ca9053ce67936db2c9aefdb75f28f`.

- Follow-up: initialize the shared 64-bit slot to one of the two accepted patterns before starting the reader, so the regression checks atomicity rather than depending on goroutine scheduling. Test adjustment: `e0f2749a872ae5f27bd923a4f040cc084b79a1c2`.

### Stage 945n follow-up — shared DataView out-of-bounds atomicity

- [x] Add a shared-store DataView regression for multi-byte reads and writes that cross the view boundary.
- [x] Assert both operations throw `RangeError` and an invalid write leaves every backing byte unchanged.
- [x] Keep the case in `js/builtin_typedarrays_test.go` alongside the existing DataView/TypedArray coverage.
- [ ] Run focused DataView tests, full CGO-disabled suite, race, and vet; resolve failures.
- [ ] Confirm latest-head Actions completion; current queued runs are not evidence of a pass.

Regression-test commit: `15d08e6115f36d22842c7197fc744885d3027bb2`.

### Stage 945n follow-up — shared TypedArray element conversion matrix

- [x] Add shared-backing coverage for Int8/Uint8, Int16/Uint16, Int32/Uint32, Float32/Float64, BigInt64, and BigUint64 element reads and writes.
- [x] Exercise signed/unsigned minimum or maximum integer values, floating-point round trips, and 64-bit BigInt lower/upper boundaries.
- [x] Keep the type matrix in the existing `js/builtin_typedarrays_test.go` test module.
- [ ] Run focused TypedArray tests, full CGO-disabled suite, race, and vet; resolve failures.
- [ ] Confirm latest-head Actions completion; queued runs do not count as successful verification.

Regression-test commit: `f82e25ae2ec258b3c00443581dcb5f8bbcc0f235`.

### Stage 945n follow-up — cross-type shared BigInt aliases

- [x] Verify a shared BigInt64Array write is observed with the corresponding unsigned BigUint64Array bit pattern.
- [x] Verify a shared BigUint64Array all-ones write is observed as `-1n` through a BigInt64Array alias.
- [ ] Execute the focused and full test suites; confirm CI completion before marking validation complete.

Regression-test commit: `80c753def36bf98d036fe56a6ac99fe9aaff37bc`.


### Stage 945n follow-up — overlapping shared TypedArray.set

- [x] Add a shared-backing regression where source and destination Uint8Array views overlap.
- [x] Assert TypedArray.set uses source-snapshot semantics and verify the exact final shared bytes.
- [ ] Run focused/full Go tests and confirm the latest Actions run completes successfully; queued runs remain unverified.

Regression-test commit: `48c661674d37c925bfd2438f1ee09155273b0266`.


### Stage 945n follow-up — mixed-width overlapping shared set

- [x] Add a shared Uint16Array-to-Uint8Array overlapping `set` regression.
- [x] Verify numeric element conversion, source-view post-write bytes, and exact backing-store contents.
- [ ] Confirm the focused and full test suites on CI; the current matrix is still queued.

Regression-test commit: `cc51b5397123ccf493df92fb80805f4a0d194d0f`.


### Stage 945n follow-up — multi-byte copyWithin and clamped conversion

- [x] Add overlapping `Uint16Array.copyWithin` coverage over a shared backing store.
- [x] Add shared `Uint8ClampedArray` round-to-even and saturation checks (`1.5`, `2.5`, `3.5`, negative, and above-255 inputs).
- [x] Keep both regressions in the existing TypedArray test module.
- [ ] Run focused/full Go tests and confirm all CI matrix jobs; current Actions queue remains unresolved.

Regression-test commit: `39a49157aa8598a5c83e5c75c299af3ae55a8984`.


### Stage 945o follow-up — shared TypedArray indexed-access atomicity

- [x] Add a cross-Runtime regression test that accesses the same synchronized backing store through independent `Uint32Array` views.
- [x] Race indexed element writes against indexed reads and reject any value other than the two complete 32-bit patterns.
- [x] Initialize the shared slot to an accepted pattern before releasing the reader, avoiding scheduler-dependent startup behavior.
- [x] Keep the regression in the existing `js/builtin_typedarrays_test.go` module test file; no new test file.
- [ ] Run the focused regression, full `CGO_ENABLED=0 go test ./...`, race tests, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Confirm exact-head GitHub Actions on Ubuntu, macOS, and Windows; queued runs are not passes. Repair any failure and continue development.

Regression-test commit: `2bfc2a96973c15d5f8585200fa452094b379f96f`.


### Stage 945p follow-up — shared TypedArray subarray alias and slice snapshot

- [x] Verify `subarray()` retains an alias to the original shared backing store at the requested element offset.
- [x] Verify `slice()` produces an independent snapshot: later shared-source writes do not change the copy, and copy writes do not leak back.
- [x] Assert exact backing bytes after mixed alias/copy mutations.
- [x] Keep coverage in `js/builtin_typedarrays_test.go`; no additional test file.
- [ ] Run focused tests, full `CGO_ENABLED=0 go test ./...`, race tests, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Confirm exact-head Actions completion on Ubuntu, macOS, and Windows; fix failures without stopping feature work.

Regression-test commit: `4a46bb0cccc4a189eb991652210491fd01e4f37a`.

- Follow-up correction: the `subarray()`/`slice()` regression expectations now account for the source view's non-zero byte offset; corrected in commit `50d293585ca446ed71ae263663388cfcbb878ff7`.


### Stage 945q follow-up — shared TypedArray search-method storage access

- [x] Audit `includes()`, `indexOf()`, and `lastIndexOf()` and identify raw reads that bypassed the synchronized shared-store path.
- [x] Add `getSharedRawElement()` / `getRawElement()` so raw equality checks read bounded bytes through the shared backing-store synchronization boundary while preserving the ordinary ArrayBuffer fast path.
- [x] Route all three search methods through the shared-aware helper.
- [x] Add a non-zero-offset shared `Uint32Array` regression covering positive/negative matches and `fromIndex` behavior in the existing `js/builtin_typedarrays_test.go` file.
- [ ] Run focused search tests, full `CGO_ENABLED=0 go test ./...`, race tests, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Confirm exact-head CI on Ubuntu, macOS, and Windows; resolve failures and continue development.

Implementation commits: `e6b61c08311c5d64b663a4d3abd0e0cf63400b9b`, `080c3c8c6dc05eedfa9b75473f29dcfad2b293f3`, `2dbdad5e681a6dcac3c635c79e5677ef259c94be`.


### Stage 945r follow-up — BigInt shared TypedArray search coverage

- [x] Extend shared raw-element search regression coverage to `BigInt64Array` with a non-zero byte offset.
- [x] Verify `includes()`, `indexOf()`, and `lastIndexOf()` for positive matches, negative BigInt values, and misses.
- [x] Keep all related tests in the existing `js/builtin_typedarrays_test.go` module test file.
- [x] Audit remaining direct TypedArray backing-slice accesses in builtins: remaining direct source reads are confined to ordinary-buffer fast paths; shared branches use `readBytes`, indexed getters, or shared element helpers.
- [ ] Run focused Uint32/BigInt64 search tests, full `CGO_ENABLED=0 go test ./...`, race tests, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Confirm exact-head Actions on Ubuntu, macOS, and Windows; repair failures without halting feature work.

Regression-test commit: `d3d0a681402aea1e8e41c8dcadb9112ae44ffe75`.


### Stage 945s follow-up — shared search element-width matrix

- [x] Extend synchronized TypedArray search coverage to 8-bit (`Uint8Array`), 16-bit (`Uint16Array`), and 64-bit unsigned BigInt (`BigUint64Array`) views.
- [x] Exercise non-zero byte offsets and verify `includes()`, `indexOf()`, and `lastIndexOf()` over each relevant width.
- [x] Keep width-matrix coverage in the existing TypedArray builtin test file.
- [ ] Execute focused tests and full Go test/race/vet suites; CI has not yet completed the queued runs.

Regression-test commit: `3ac9c79bb5574bd5ebd63716555f8590e2cddc84`.


### Stage 945t — DataView / TypedArray cross-view aliasing

- [x] Audit DataView numeric accessors: reads and writes route through `arrayBufferObject.readBytes` / `writeBytes`, which dispatch to the synchronized shared byte store.
- [x] Add a cross-view regression proving DataView multi-byte writes are visible through a Uint8Array alias and Uint8Array writes are visible through DataView reads.
- [x] Assert the exact shared backing bytes after both directions of access.
- [ ] Run focused DataView/TypedArray cross-view tests, full Go test/race/vet suites, and confirm all platform CI jobs.

Regression-test commits: `937720e6ff020aeed5ea2e098ed0d63f84d91c80`, `530352f7d6bdbe240e3a635b43c3d848e18a6c28`, `829643f5ca8746952e9eca4a2f821c547fccfc95`.

- [x] Normalize the new cross-view regression test formatting. Formatting commit: `35d05585428b77e860036314458ddbdac3558fdf`.


### Stage 945u — Shared TypedArray sort snapshot semantics

- [x] Audited `copyWithin()` and TypedArray-to-TypedArray `set()` shared-store paths; both snapshot source data before writing, preserving overlap behavior.
- [x] Audited `sort()`; it copies indexed values into a temporary TypedArray before invoking comparator callbacks, then writes the sorted snapshot back.
- [x] Added `TestSharedTypedArraySortComparatorUsesInitialSnapshot`: comparator mutates the original shared view while sorting; final order must still reflect the initial snapshot.
- [ ] Execute focused tests, full Go tests, race detector, vet, and confirm platform CI results.

Regression commits: `98e5bae1fd8a005be4c2f95c4a836dbb379b7738`, `74a662197b20429f4e901f20189e0caa057ee78b`, `3bd60fe6279064e2f3a09ecd3e0b79ec37cc467c`.

**Scope note:** no Atomics implementation or Atomics-named source/test file was found in the current repository tree. Atomics support remains an explicit follow-up gap; this audit does not claim it is implemented.


### Stage 945v — Shared TypedArray callback iteration semantics

- [x] Audited `map()`, `filter()`, `reduce()`, `reduceRight()`, `forEach()`, and `fill()` shared access paths: indexed reads and writes use synchronized TypedArray accessors; `filter()` snapshots the selected element bytes before invoking the callback.
- [x] Added `TestSharedTypedArrayCallbackMethodsObserveLiveIndexedValues` to verify `map()`, `filter()`, and `reduce()` observe callback writes to later indices during sequential iteration.
- [ ] Execute focused callback-method regression, full Go tests, race detector, vet, and confirm platform CI.

Regression-test commit: `1a8c4ee21368bce4f2b16f9dc4ce5eb23e09d06f`.


### Stage 945w — Predicate callbacks and sort exception safety

- [x] Extend the shared live-index callback regression to `every()`, `some()`, `find()`, and `findIndex()`; each callback mutates a later shared element and verifies the later iteration observes it.
- [x] Add `TestSharedTypedArraySortComparatorThrowDoesNotWriteSortedSnapshot`: comparator-side mutation remains visible, while a thrown comparator prevents the sorted temporary snapshot from being written back.
- [ ] Execute focused callback/sort tests, full Go tests, race detector, vet, and confirm platform CI.

Regression-test commits: `7827dd7ed3ee4bccc62c5a038d258e5f81ceb3de`, `e9f153c16fc16d72d45b2a7346df79d62dbbbc61`.


### Stage 945x — Reverse callback iteration and fill boundary coverage

- [x] Add shared-store live-read regressions for `findLast()`, `findLastIndex()`, and `reduceRight()`; callbacks mutate a lower index before the loop reaches it.
- [x] Add shared `fill()` regressions for negative start/end indices, reversed bounds (no-op), and BigInt element conversion.
- [ ] Execute focused callback/fill tests, full Go tests, race detector, vet, and confirm Ubuntu/macOS/Windows CI.

Regression-test commits: `61fcd993c65a920a6c7ef895423394f162b158bd`, `757c58bc2cd532fa0643452e3d27544e2e113e4b`.


### Stage 945y — Iterator live reads and filter capture semantics

- [x] Audited the shared TypedArray iterator implementation: `values()` and `entries()` use the generic array iterator, which reads the current indexed property on each `next()` call.
- [x] Added `TestSharedTypedArrayIteratorsObserveLiveValues` to verify mutations made between iterator steps are visible for both values and entries.
- [x] Added `TestSharedTypedArrayFilterCapturesValueBeforeCallbackMutation` to verify filter captures the current element before callback execution while retaining callback writes to shared storage.
- [ ] Execute focused iterator/filter tests, full Go tests, race detector, vet, and confirm Ubuntu/macOS/Windows CI.

Regression-test commit: `1b1a5c1f2e3571d4390a94009828dd3e4d1c75e8`.
