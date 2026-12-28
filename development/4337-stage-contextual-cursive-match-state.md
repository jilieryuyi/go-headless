# Stage 4337 — contextual CursivePos match-state ownership

**Date:** 2026-12-28  
**Status:** IMPLEMENTED — awaiting local validation

## Finding

The contextual child CursivePos path retained its child Lookup VariationIndex
cache, but rebuilt `matchedCursivePairs` for every PosLookupRecord. Repeated
records targeting the same pair could therefore apply the same CursivePos
attachment more than once, despite belonging to one child Lookup execution.

## Changes

- [x] Store successfully consumed CursivePos pair keys in the child Lookup's
      execution context, alongside its Lookup-scoped VariationIndex cache.
- [x] Keep per-record temporary masking separate from persistent consumed-pair
      state, so distinct target pairs in the same child Lookup remain eligible.
- [x] Allocate a child execution context even when the lookup has no Device or
      VariationIndex tables; match-state ownership must not depend on devices.
- [x] Add `TestGPOSContextualCursivePosRepeatedRecordDoesNotReapplyPair` to
      existing `font_test.go`, comparing one record with two identical records.
- [x] Commit production changes: `0bb443a7`, `b85f5687`.
- [x] Commit regression test: `ac9493da`.

## Validation

Static source review only; local Go tests have not been run here. Run:

```sh
go test ./... -run 'TestGPOSContextualCursivePos(RepeatedRecordDoesNotReapplyPair|RecordsReuseChildVariationIndexCache)|TestOpenTypeGPOSNestedCursiveUsesChildMarkFilteringSet|TestGPOSContextualRTLChildCursiveRollsBackWhenLaterRecordFails' -count=1 -v -timeout=120s
go test ./... -json -timeout=300s
```

CI results remain ignored. No new test file was added.

## Follow-up — distinct target pairs within one child Lookup

A further regression now covers two sibling PosLookupRecords targeting
successive pairs in the same three-glyph cursive chain. It asserts that the
second pair remains eligible after the first pair is consumed and that its
position is computed from the already positioned intermediate glyph.

- [x] Add `TestGPOSContextualCursivePosSiblingRecordsKeepDistinctPairs` to
      existing `font_test.go`.
- [x] Assert both pair placements, including propagated X/Y origins.
- [ ] Await local focused and full-suite test feedback; CI remains ignored.

No production code changed in this follow-up.
