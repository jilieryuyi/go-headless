# Stage 748 — CSS `:dir(auto)` live child-tree mutation

**Status: PLAN ARCHIVED — implementation in progress**

## Context
Stages 738–747 cover live text and `dir` attribute changes. This increment closes the adjacent structural-mutation gap: changing the child tree must immediately affect the first-strong scan and inherited descendant matching.

## Acceptance criteria
- [ ] Verify a neutral-only child tree falls back to LTR.
- [ ] Append an RTL strong text node and verify the `dir=auto` ancestor and inherited descendant become RTL.
- [ ] Insert an earlier LTR strong text node and verify first-strong tree order changes both matches to LTR.
- [ ] Remove that node and verify RTL is restored.
- [ ] Keep regressions in root `css_test.go`; modify `css.go` only if a test exposes a defect.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure or delay does not stop the next increment.

## Implementation plan
1. Archive this plan before changing code.
2. Add a focused structural-mutation regression to root `css_test.go`.
3. Run focused tests and record exact-head CI/fuzz results.
4. Update the master plan and roadmap.

## Progress
- [x] Plan archived before implementation.
- [ ] Add and run structural mutation regression.
- [ ] Record exact-head Go Test/Vet and CSS fuzz.

