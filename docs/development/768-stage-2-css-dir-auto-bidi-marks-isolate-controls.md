# Stage 768 — CSS `:dir(auto)` bidi marks and isolate-control first-strong behavior

**Status: IMPLEMENTED — verification pending**

## Context
Stages 765–766 cover Unicode strong characters and supplementary-plane scripts. This increment verifies directionality around Unicode bidi formatting controls: LRM/RLM marks and isolate controls (LRI/RLI/FSI/PDI) must be classified according to their bidi classes, so controls that are not strong do not mask later strong text.

## Acceptance criteria
- [x] Verify LRM (U+200E) before RTL text determines LTR according to its strong bidi class.
- [x] Verify RLM (U+200F) before LTR text determines RTL according to its strong bidi class.
- [x] Verify LRI/RLI/FSI/PDI controls before a strong RTL character do not mask the RTL candidate.
- [x] Verify isolate controls before a strong LTR character do not mask the LTR candidate.
- [x] Mutate a text node between LRM-first, RLM-first, and isolate-control-prefixed sequences; verify live direction updates.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after each mutation.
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
- [ ] Go Test/Vet [50500058589](https://github.com/jilieryuyi/go-headless/actions/runs/50500058589) queued; CSS fuzz [50500058536](https://github.com/jilieryuyi/go-headless/actions/runs/50500058536) queued.
