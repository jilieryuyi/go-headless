# Font Stage 4334 — reconcile MarkToBase cache regression result (2026-12-28)

## Current evidence

- The latest supplied local failure reports `TestGPOSMarkToBaseWrapperRetainsLookupVariationCache` producing XOffset 6 on pass 1, expected 3.
- The current `main` branch head inspected for this checkpoint is `62b595b3877d20ceb51a35b5327edbd4ac66deff` (`test(font): isolate MarkToBase cache reuse regression`).
- At that revision, the existing test in `font_test.go` explicitly resets only the mark's `XOffset` and `YOffset` to zero before pass 1, while retaining the same child Lookup context and VariationIndex cache.
- The production MarkToBase operation composes offsets onto the current run. Applying it twice to the already-positioned mark is not idempotent: the second application naturally accumulates the prior result (3 + 14 - 1 - 10 = 6). The test must reset the starting glyph origin to isolate cache retention.
- The current remote test source already contains that reset and expects XOffset 3 on both passes. Therefore the supplied failure is inconsistent with the current committed test body, not evidence that the production cache path should be changed again.

## Status

**IN_PROGRESS — awaiting local source synchronization and focused validation.** No speculative production change is made.

## Next acceptance steps

1. Synchronize the local checkout to `62b595b3877d20ceb51a35b5327edbd4ac66deff` (or a later `main` commit containing the same reset).
2. Run the focused MarkToBase wrapper/cache tests, then the repeated attachment, repeated PairPos, sparse contextual cache, and nested rollback regressions.
3. If the wrapper test still reports 6 on pass 1 at the synchronized revision, provide the complete verbose output and the local `git rev-parse HEAD`; re-inspect the exact test body before changing production behavior.
4. Close Stage 4334 only after the focused cache-retention and rollback regressions pass locally.

CI results are excluded. All font tests remain in the existing `font_test.go`; no test file is added.

## Follow-up refinement

The current fixture initializes the mark origin to zero implicitly and resets it only before the second pass. Make the test setup more explicit in the next code edit: reset both mark offsets to zero immediately before **each** invocation, then assert the resulting offsets and child-cache count. This makes every pass independent of the preceding positioning result and keeps the test focused on cache retention rather than accumulated glyph origins.

Do not change the production offset-composition algorithm solely to make repeated application idempotent. The wrapper intentionally composes onto the caller's current shaped run.
