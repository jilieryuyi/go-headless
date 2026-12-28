# Font Stage 4335 — isolate direct CursivePos cache ownership (2026-12-28)

## Failure

Local full-suite feedback reports one failure in
`TestOpenTypeCursiveVariationIndexFailureRollsBackEarlierPairAndMatchState`.
The first, successful two-glyph control call mutates the caller-provided
VariationIndex cache. The test expects glyph positioning to succeed while the
caller's cache remains byte-for-byte unchanged.

## Root cause

`applyOpenTypeCursivePositioningWithLookup` staged clusters and match-state,
but passed the caller's `gposDeviceContext` directly into the in-place
positioner. The in-place operation therefore wrote memoized VariationIndex
entries into caller-owned cache state. Its rollback snapshot only restored
that cache on error; success intentionally retained the writes, violating the
public wrapper's isolation boundary.

Selected-pass execution has a separate in-place entry point:
`applySelectedGPOSCursiveSubtableInPlace`. That path must continue sharing
the selected Lookup's cache across subtables and must not be changed by this
fix.

## Change

- [x] Clone the device context at the public CursivePos wrapper boundary.
- [x] Copy normalized coordinates and seed an operation-local cache from the
      caller cache, when one exists.
- [x] Execute the staged CursivePos operation against the local context.
- [x] Do not publish local cache writes or cache allocation back to caller state.
- [x] Preserve the selected-pass in-place path and its shared Lookup cache.
- [x] Commit directly to `main`: `e1401a10`.

## Validation

Local Go tests cannot be executed through the GitHub file interface.
Request focused validation for:
`TestOpenTypeCursiveVariationIndexFailureRollsBackEarlierPairAndMatchState`,
the related CursivePos rollback/cache tests, then the full
`go test ./... -json -timeout=300s` run. CI results remain ignored.

**Status:** IMPLEMENTED — awaiting local test feedback. No new test file added;
existing font tests remain consolidated.

## Follow-up — preserve contextual child Lookup cache reuse

A static call-site audit found that `applyGPOSReferencedLookupAtValidatedEntryWithContexts`
still routed nested CursivePos through the public direct-call wrapper. Since
that wrapper now correctly isolates caller cache writes, repeated contextual
PosLookupRecords would lose the child Lookup's memoized VariationIndex entries.

- [x] Route nested contextual CursivePos through
      `applySelectedGPOSCursiveSubtableInPlace`, using its already isolated
      child Lookup context.
- [x] Add a regression to the existing `font_test.go` proving repeated
      contextual CursivePos targets retain one child cache entry and do not
      mutate the parent cache.
- [x] Commit production and test changes directly to `main`:
      `47b07412`, `5ee8e4c6`.

**Validation:** Static source inspection only; local Go tests remain pending.
Run `go test ./... -run 'Test(OpenTypeCursive|GPOSCursive|GPOSContextualCursive)' -count=1 -v -timeout=120s`
and then the full suite. CI remains ignored.
- [x] Preserve the previous public-wrapper LookupFlag validation when switching
      the nested child call to the in-place executor; validate each referenced
      child subtable before execution.
- [x] Commit this validation-preserving adjustment directly to `main`:
      `aa39907c`.
- [x] Extend the contextual CursivePos regression to verify repeated references
      to one child Lookup reuse one cache while a different child Lookup gets
      a distinct cache; both remain isolated from the parent.
- [x] Commit the additional regression directly to `main`: `90d338f1`.

## Stage 4338 — RTL contextual CursivePos record order

**Date:** 2026-12-28  
**Status:** IMPLEMENTED — awaiting local validation

Added `TestGPOSContextualRTLChildCursiveRecordsResolveRightToLeft` to
existing `font_test.go`. The fixture has a three-glyph RTL cursive chain and
two PosLookupRecords targeting adjacent pairs. The records are encoded from
the rightmost pair toward the leftmost pair, allowing the right pair's
cross-stream placement to feed the preceding pair.

The test asserts the expected Y offsets `[32, 36, 40]` and X offsets
`[0, 18, 16]`. This documents the record ordering required for reverse RTL
chain propagation; it does not reorder PosLookupRecords or alter production
execution semantics.

Validation commands:

```sh
go test ./... -run 'TestGPOSContextualRTLChildCursiveRecordsResolveRightToLeft|TestGPOSContextualCursivePos(RepeatedRecordDoesNotReapplyPair|SiblingRecordsKeepDistinctPairs|RecordsReuseChildVariationIndexCache)|TestGPOSContextualRTLChildCursiveRollsBackWhenLaterRecordFails' -count=1 -v -timeout=120s
go test ./... -json -timeout=300s
```

Local Go tests have not been run here. CI results remain ignored. No new test
file was added.

## Stage 4339 — contextual attachment first-match state

**Date:** 2026-12-28  
**Status:** IMPLEMENTED — awaiting local validation

The contextual child attachment branch previously called the public staged
wrappers for MarkToBase, MarkToLigature, and MarkToMark. Those wrappers clone
and replace the lookup's attachment match-state map on commit. The branch
then inspected its original local map to decide whether the target had
matched. That map could remain unchanged, allowing a later subtable in the
same child Lookup to execute even though an earlier subtable had already
positioned the target.

Changed the nested branch to call the corresponding in-place executors.
The parent contextual transaction already stages the full cluster run, and
the child Lookup owns its isolated device context, so the in-place path
preserves both transaction ownership and shared target match state.

Added `TestGPOSContextualMarkToMarkStopsAfterFirstMatchingSubtable` to
existing `font_test.go`. Its first MarkToMark subtable successfully attaches
the target; a later sibling contains an unsupported outline-point anchor
that would fail if incorrectly executed. The test asserts successful
execution and the first subtable's resulting offsets.

Validation commands:

```sh
go test ./... -run 'TestGPOSContextualMarkToMarkStopsAfterFirstMatchingSubtable|TestOpenTypeGPOSNestedMarkToMarkUsesChildMarkFilteringSet|TestGPOSContextualMarkToMarkUsesContextualMarkTo(Base|Ligature)ParentOffset|TestGPOSMarkToMarkSubtablesShareVariationIndexCache' -count=1 -v -timeout=120s
go test ./... -json -timeout=300s
```

Local Go tests have not been run here. CI results remain ignored. No new test
file was added.


## Stage 4340 follow-up — cover nil caller cache allocation

Added direct-wrapper regression coverage to the existing `font_test.go` for a caller `gposDeviceContext` whose `variationCache` starts nil:

- A successful CursivePos call resolves the valid VariationIndex and produces the expected glyph offsets without publishing a cache pointer to the caller.
- A later invalid VariationIndex rolls back the earlier pair's glyph positions and match-state map, and still leaves the caller cache nil.
- Existing preallocated-cache success/failure assertions remain unchanged.

The regression and plan update were committed directly to `main`:
`345a57e23cb7798d9f7ebe538970eb54aeebcd83` (test) and the plan update is tracked separately.

**Validation:** source review only; local Go tests remain pending. Run the focused CursivePos LTR/RTL rollback/cache tests, then `go test ./... -json -timeout=300s`. CI results remain ignored.


## Stage 4341 — reconcile repeated attachment child-cache failure

The previously supplied `TestGPOSRepeatedAttachmentPosLookupRecordsShareChildVariationIndexCache` failure (child cache count `0`, expected `1`; diagnostic revision `8397242`) was reported at 14:41 UTC. The current `main` subsequently received the nested attachment dispatch change `b21725e33bab53e68fff6faec423f0b63724dbb4` at 15:07 UTC. That change routes contextual child MarkToBase, MarkToLigature, and MarkToMark execution through the in-place subtable helpers, keeping the enclosing contextual transaction's child Lookup context/cache and match map in the same execution boundary. Commit `a5636e9c4bf918fb8265669667c047b1e6342ea5` also preserves cache identity in the public attachment wrappers.

The current regression source retains per-target checks and includes expanded diagnostics. It is not appropriate to infer that the old failure still reproduces on this later source revision, nor to make another speculative production change without the diagnostic values.

- [x] Correlate the supplied failure with the later implementation commits.
- [x] Verify current `main` retains the child context in `lookupContexts` across repeated target executions.
- [ ] Re-run `TestGPOSRepeatedAttachmentPosLookupRecordsShareChildVariationIndexCache` on current `main`, recording `git rev-parse HEAD`.
- [ ] If it fails, use the full diagnostic (target, child context/cache pointers, parent cache, contextSet, offsets, records, Device) to locate the remaining break.
- [ ] If it passes, run related child-cache and rollback tests, then the full local Go suite.

**Status:** AWAITING VALIDATION OF POST-FIX MAIN. No test was weakened and no new test file was added. CI remains ignored.


## Stage 4342 — attachment VariationIndex fixture contract

The repeated attachment child-cache regression currently uses `AnchorFormat: 3` for both base anchors and attaches the VariationIndex Device table through `XDevice`. This matters: Anchor format 1 contains only design coordinates and does not evaluate Device/VariationIndex adjustments, so a format-1 fixture would correctly leave the child cache empty even when the production cache path is functioning.

Source trace on current `main`:

1. `applyGPOSReferencedLookupAtValidatedEntryWithContexts` creates and retains a child Lookup context per LookupList index.
2. Its MarkToBase branch invokes `applyOpenTypeMarkToBaseWithLookupInPlace` with that child context.
3. The in-place MarkToBase executor resolves the base anchor via `effectiveGPOSAnchorPositionForGlyph`.
4. Anchor format 3 reaches `effectiveGPOSAnchorCoordinates`, which calls `gposVariationDeviceCache.evaluate` for the XDevice entry.

Removed the stale diagnostic `t.Log` revision string and documented the format-3 requirement inline in the existing test. Commit: `d4935fbe1eafce5899e45ebbe92bc13f4948a463`.

- [x] Confirm the current fixture uses format 3 and the production call path evaluates its VariationIndex.
- [x] Retain the detailed per-target child/parent cache diagnostics.
- [ ] Run the focused regression on current `main` and verify the child cache contains exactly one entry after both targets.
- [ ] Run related cache-reuse and rollback tests, then the full local Go suite.

**Status:** SOURCE CONTRACT REVIEWED; local runtime validation remains pending. This does not claim the earlier reported test passed. CI remains ignored.


## Stage 4343 — transactional publication of attachment Lookup caches

A follow-up review found that the public MarkToBase, MarkToLigature, and MarkToMark wrappers eagerly allocated `context.variationCache` before executing their staged positioning transaction. On a late VariationIndex error, they restored the cache contents but left the newly allocated pointer published to the caller. This differed from the CursivePos direct-wrapper nil-cache ownership boundary.

Added `gposAttachmentOperationDeviceContext` to centralize the boundary:

- Existing non-nil Lookup cache pointers are reused in place, preserving successful memoization and pointer identity.
- A nil caller cache is represented by an operation-local context copy and private cache.
- Failure restores the cache snapshot and never publishes a new pointer.
- Success publishes the newly allocated cache only after positioning has committed.

Applied this behavior to all three public attachment wrappers. Added `TestGPOSMarkToBaseWrapperPublishesNilCacheOnlyOnSuccess` in the existing `font_test.go`; it covers successful cache publication and a two-mark transaction where the first VariationIndex succeeds and the later one fails, requiring both glyph state and nil cache ownership to roll back.

Commits: `9effe204d791cc6f2efcd6dc518fac0e9267234d` (implementation), `772c9a9e55da2fcff39c9e9d0678abeb042fec10` (test), `5a4adacc404c9524a25b61f77563226e937db322` (plan).

- [x] Share one cache-staging helper across MarkToBase, MarkToLigature, and MarkToMark wrappers.
- [x] Preserve existing cache identity and reuse when a caller supplies a cache.
- [x] Keep a newly allocated cache private on failure and publish it only on success.
- [x] Add success/failure regression coverage in `font_test.go`.
- [ ] Run focused and full local tests; local execution is unavailable in this GitHub-only environment.

**Status:** CODE AND REGRESSION COMMITTED; local Go formatting and runtime validation pending. CI remains ignored.


## Stage 4344 — strict nil-cache rollback assertions

Extended existing attachment failure regressions to check the public cache-ownership boundary directly. MarkToMark now requires a nil caller cache to remain nil after a late VariationIndex error (the prior assertion allowed an empty cache allocation). MarkToLigature now verifies that a successful operation publishes its VariationIndex cache and that the same later-error scenario with a nil caller cache neither publishes a cache nor changes the caller's glyph state. Existing non-nil cache snapshot rollback coverage remains intact.

All tests remain in `font_test.go`. Commit: `d18649462ddf9150efa6879774ff20192887a635`.

- [x] Require MarkToMark nil-cache identity to survive late failure.
- [x] Cover MarkToLigature cache publication on success and nil-cache isolation on failure.
- [ ] Run focused wrapper tests and the full local suite; local execution is pending.

**Status:** TEST CONTRACT STRENGTHENED; no claim of runtime pass. CI remains ignored.


## Stage 4345 — MarkToMark successful cache publication

Added a wrapper-level success case to the existing `font_test.go`: with a nil caller cache, a MarkToMark operation evaluates a format-3 VariationIndex anchor, commits the expected glyph offset, and publishes one populated cache entry. This complements the strict nil-cache failure rollback assertions and the existing MarkToBase/MarkToLigature success coverage.

- [x] Assert successful MarkToMark publishes one VariationIndex cache entry.
- [x] Assert the resulting mark offset is the expected evaluated position.
- [ ] Run focused attachment wrapper tests and the full local suite; execution remains pending.

**Status:** REGRESSION COMMITTED; no production changes and no runtime-pass claim. CI remains ignored.

**Commit:** `08f2d5366041a2ca6c6b319fabee45ea9ce6139e`.


## Stage 4346 — attachment Lookup cache identity reuse

Extended the successful MarkToLigature and MarkToMark wrapper fixtures to execute the same positioning operation twice, resetting glyph origins between passes. Both now assert that the initially published VariationIndex cache pointer remains identical and that the memoized entry count remains one. This complements the existing MarkToBase repeated-wrapper retention regression and checks that successful nil-cache publication does not break subsequent Lookup cache ownership.

- [x] MarkToLigature cache pointer identity and single-entry reuse.
- [x] MarkToMark cache pointer identity and single-entry reuse.
- [ ] Run focused wrapper cache tests and the full local suite; execution is pending.

**Status:** TESTS COMMITTED; no production changes and no runtime-pass claim. CI remains ignored.

**Commit:** `fa781c2a7685d175b109fed2e703552eb7b2741d`.


## Stage 4347 — MarkToMark fixture offset correction

The user's focused run identified one failure in the newly added successful MarkToMark wrapper regression: actual XOffset was 3 while the test expected 13. Inspection of the in-place positioning formula confirms the expected value must include subtraction of the parent cluster advance: parent anchor (10) + VariationIndex delta (4) − mark anchor (1) − parent advance (10) = 3. Updated both initial and repeated invocation assertions to expect 3. This is a test-fixture expectation correction, not a production behavior change.

- [x] Correct initial successful MarkToMark expected offset.
- [x] Correct repeated successful MarkToMark expected offset.
- [ ] Re-run the user's focused test command and then the full suite; no rerun has been performed here.

**Status:** FIX COMMITTED; awaiting runtime revalidation. CI remains ignored.

**Commit:** `b1d9a6bb1bb9bcfa028a8875e0aad29db3947e6d`.
