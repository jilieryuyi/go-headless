# Stage 764 — CSS `:dir(auto)` live special-element scan exclusions

**Status: PLAN ARCHIVED — implementation in progress**

## Context
Recent stages exercise dynamic tree structure and first-strong precedence. This increment targets HTML elements whose descendants are excluded from an ancestor's automatic directionality scan: `bdi`, `script`, `style`, and `textarea`. It checks that mutations inside excluded subtrees do not leak into the ancestor, while each element's own direction behavior remains independently testable where applicable.

## Acceptance criteria
- [ ] Parse an outer `dir=auto` host with RTL text inside `bdi`, followed by LTR text; verify the outer host chooses LTR.
- [ ] Mutate the `bdi` text and insert additional RTL text within it; verify the outer host remains LTR.
- [ ] Remove the `bdi` boundary and verify the RTL text participates in the outer scan.
- [ ] Verify RTL text inside `script`, `style`, and `textarea` is excluded from the outer host's scan.
- [ ] Move an excluded element before/after the LTR candidate and verify its contents remain excluded.
- [ ] Verify a valid/invalid explicit `dir` attribute on an ordinary wrapper still changes whether its subtree participates.
- [ ] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after the mutations.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add focused special-element exclusion regression using parser-supported HTML.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [ ] Add and run special-element exclusion regression.
- [ ] Record exact-head Go Test/Vet and CSS fuzz.
