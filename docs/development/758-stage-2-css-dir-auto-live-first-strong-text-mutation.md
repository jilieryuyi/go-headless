# Stage 758 — CSS `:dir(auto)` live first-strong candidate text mutation

**Status: IMPLEMENTED — verification pending**

## Context
Stage 757 verifies that sibling order determines which strong character wins. This increment keeps tree order stable and mutates the text content of the first candidate, verifying that directionality falls through to the next strong candidate when the earlier text becomes neutral, and switches back when a strong character is introduced.

## Acceptance criteria
- [ ] Parse a `dir=auto` container with RTL text in the first child and LTR text in the second; verify RTL.
- [x] Mutate the first child's text node to neutral characters; verify the second child's LTR text now determines direction.
- [x] Mutate the second child's text node to RTL; verify the container changes to RTL.
- [x] Mutate the first child's text node to LTR; verify the first candidate takes precedence over the later RTL text.
- [x] Mutate the first candidate back to neutral; verify the later RTL candidate becomes decisive again.
- [x] Make both candidates neutral; verify the default LTR result.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after each meaningful text mutation.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add a focused text-node mutation regression with stable sibling order.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add first-strong candidate text mutation regression in test commit `29dd764a397496d59c1d4a8c1dab93f161166b1e`.
- [ ] Go Test/Vet [50498178847](https://github.com/jilieryuyi/go-headless/actions/runs/50498178847) queued; CSS fuzz [50498178846](https://github.com/jilieryuyi/go-headless/actions/runs/50498178846) queued.
