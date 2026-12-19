# Stage 748 — CSS `:dir(auto)` live child-tree mutation

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz in progress**

## Context
Stages 738–747 cover live text and `dir` attribute changes. This increment closes the adjacent structural-mutation gap: changing the child tree must immediately affect the first-strong scan and inherited descendant matching.

## Acceptance criteria
- [x] Verify a neutral-only child tree falls back to LTR.
- [x] Append an RTL strong text node and verify the `dir=auto` ancestor and inherited descendant become RTL.
- [x] Insert an earlier LTR strong text node and verify first-strong tree order changes both matches to LTR.
- [x] Remove that node and verify RTL is restored.
- [x] Keep regressions in root `css_test.go`; no production change was needed.
- [x] Go Test/Vet [50496203924](https://github.com/jilieryuyi/go-headless/actions/runs/50496203924) passed on Ubuntu/macOS/Windows.
- [ ] CSS fuzz [50496203957](https://github.com/jilieryuyi/go-headless/actions/runs/50496203957) remains in progress.

## Implementation plan
1. Archive this plan before changing code.
2. Add a focused structural-mutation regression to root `css_test.go`.
3. Run focused tests and record exact-head CI/fuzz results.
4. Update the master plan and roadmap.

## Progress
- [x] Plan archived before implementation.
- [x] Add structural mutation regression in commit `7b3099ad0a3c4bea47252fe269f1e1a959c139eb`.
- [x] Exact-head Go Test/Vet [50496203924](https://github.com/jilieryuyi/go-headless/actions/runs/50496203924) passed.
- [ ] CSS fuzz [50496203957](https://github.com/jilieryuyi/go-headless/actions/runs/50496203957) remains in progress.

