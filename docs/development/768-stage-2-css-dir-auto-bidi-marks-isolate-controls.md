# Stage 768 — CSS `:dir(auto)` bidi marks and isolate-control first-strong behavior

**Status: PLAN ARCHIVED — implementation in progress**

## Context
Stages 765–766 cover Unicode strong characters and supplementary-plane scripts. This increment verifies directionality around Unicode bidi formatting controls: LRM/RLM marks and isolate controls (LRI/RLI/FSI/PDI) must be classified according to their bidi classes, so controls that are not strong do not mask later strong text.

## Acceptance criteria
- [ ] Verify LRM (U+200E) before RTL text determines LTR according to its strong bidi class.
- [ ] Verify RLM (U+200F) before LTR text determines RTL according to its strong bidi class.
- [ ] Verify LRI/RLI/FSI/PDI controls before a strong RTL character do not mask the RTL candidate.
- [ ] Verify isolate controls before a strong LTR character do not mask the LTR candidate.
- [ ] Mutate a text node between LRM-first, RLM-first, and isolate-control-prefixed sequences; verify live direction updates.
- [ ] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after each mutation.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add focused bidi-mark/isolate-control first-strong and live mutation coverage.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [ ] Add and run bidi mark/isolate-control regression.
- [ ] Record exact-head Go Test/Vet and CSS fuzz.
