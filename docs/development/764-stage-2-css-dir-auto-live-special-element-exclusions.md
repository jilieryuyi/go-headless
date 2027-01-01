# Stage 764 — CSS `:dir(auto)` live special-element scan exclusions

**Status: IMPLEMENTED — verification pending**

## Context
Recent stages exercise dynamic tree structure and first-strong precedence. This increment targets HTML elements whose descendants are excluded from an ancestor's automatic directionality scan: `bdi`, `script`, `style`, and `textarea`. It checks that mutations inside excluded subtrees do not leak into the ancestor, while each element's own direction behavior remains independently testable where applicable.

## Acceptance criteria
- [x] Parse an outer `dir=auto` host with RTL text inside `bdi`, followed by LTR text; verify the outer host chooses LTR.
- [x] Mutate the `bdi` text and insert additional RTL text within it; verify the outer host remains LTR.
- [x] Remove the `bdi` boundary and verify the RTL text participates in the outer scan.
- [x] Verify RTL text inside `script`, `style`, and `textarea` is excluded from the outer host's scan.
- [x] Move excluded elements before/after the LTR candidate and verify their contents remain excluded.
- [x] Verify a valid/invalid explicit `dir` attribute on an ordinary wrapper still changes whether its subtree participates.
- [x] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after the mutations.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add focused special-element exclusion regression using parser-supported HTML.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [x] Add special-element exclusion regression in test commit `b398e1f95f5d88d7e55aa936e30d5f2a4347e4cf`.
- [ ] Go Test/Vet [50499413025](https://github.com/jilieryuyi/go-headless/actions/runs/50499413025) queued; CSS fuzz [50499413016](https://github.com/jilieryuyi/go-headless/actions/runs/50499413016) queued.
