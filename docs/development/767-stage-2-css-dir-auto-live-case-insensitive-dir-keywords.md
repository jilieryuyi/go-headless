# Stage 767 — CSS `:dir(auto)` live case-insensitive direction keyword boundaries

**Status: IMPLEMENTED — verification pending**

## Context
The automatic-direction scan treats valid descendant `dir` values as boundaries. This increment verifies that HTML's ASCII-case-insensitive direction keywords are recognized consistently during live attribute changes, and that changing a keyword to an invalid value or removing it restores ancestor scanning.

## Acceptance criteria
- [x] Parse an outer `dir=auto` host with a nested wrapper using uppercase `dir=LTR` around RTL text and a later LTR candidate; verify the outer host skips the wrapper.
- [x] Change the nested value to uppercase `AUTO`; verify the wrapper computes its own RTL direction and remains a boundary to the outer scan.
- [x] Change the nested value to uppercase `RTL`; verify the wrapper is explicitly RTL and remains excluded from the outer scan.
- [x] Change the nested value to an invalid keyword; verify its RTL text participates in the outer scan.
- [x] Remove the nested `dir` attribute; verify the RTL text continues to participate.
- [x] Restore a mixed-case valid keyword and verify the boundary is recognized again.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after each attribute mutation.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add focused live direction keyword case mutation coverage.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add case-insensitive direction keyword regression in test commit `2af78745f428d85d1c63b3456da92bd98ab713a3`.
- [ ] Go Test/Vet [50499934173](https://github.com/jilieryuyi/go-headless/actions/runs/50499934173) queued; CSS fuzz [50499934166](https://github.com/jilieryuyi/go-headless/actions/runs/50499934166) queued.
