# Stage 753 — CSS `:dir(auto)` live input value and type mutation

**Status: IMPLEMENTED — verification pending**

## Context
Existing coverage verifies value-based automatic directionality for URL and other input states at parse time. This increment checks that changing an input's `value` and `type` attributes after parsing is reflected immediately by `:dir()`, including selector composition and inherited direction.

## Acceptance criteria
- [x] Mutate a text-like input value from neutral to RTL and verify `:dir(rtl)` and `:dir(ltr)` update immediately.
- [x] Mutate the value from RTL to LTR and verify direction changes in the opposite direction.
- [x] Change input type to a state that does not derive direction from value (checkbox) and verify the auto-direction result becomes LTR.
- [x] Change type back to text and verify the value-derived direction returns.
- [x] Verify explicit `dir=ltr` / `dir=rtl` override value-derived direction and removal of explicit dir restores value-derived direction.
- [x] Verify `:is()`, `:not()`, and an ancestor `:has()` selector see the changed direction without reparsing the document.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add one focused regression using parsed HTML and direct DOM attribute mutations.
3. Update master plan and roadmap.
4. Record exact-head CI results when available and continue.

## Progress
- [x] Plan archived before implementation.
- [x] Add input value/type mutation regression in test commit `18f3a4b26f0749dd63d2863602a7eaa72b1d3505`.
- [ ] Go Test/Vet [50497071561](https://github.com/jilieryuyi/go-headless/actions/runs/50497071561) queued; CSS fuzz [50497071595](https://github.com/jilieryuyi/go-headless/actions/runs/50497071595) in progress.
