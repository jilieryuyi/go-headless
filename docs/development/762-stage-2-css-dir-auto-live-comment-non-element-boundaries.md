# Stage 762 — CSS `:dir(auto)` dynamic comment and non-element node boundaries

**Status: PLAN ARCHIVED — implementation in progress**

## Context
Stage 761 exercises text-node structure changes. This increment checks that comments and other non-element nodes do not alter first-strong precedence, while element wrappers and valid directionality boundaries retain their defined scan behavior when siblings are inserted or removed around them.

## Acceptance criteria
- [ ] Parse an auto-direction host with a leading comment, neutral text, and later LTR text; verify LTR.
- [ ] Insert RTL text adjacent to comments and verify comments do not interrupt or reorder first-strong scanning.
- [ ] Remove and reinsert comments around the RTL candidate; verify direction remains governed by text order.
- [ ] Insert a processing-instruction or other supported non-element node before the first strong text, if the parser/DOM supports it; verify it is ignored by the scan.
- [ ] Move the RTL text behind the LTR candidate and verify LTR precedence.
- [ ] Add a valid nested `dir=ltr` element around the RTL candidate and verify the ancestor skips its subtree.
- [ ] Remove the direction boundary and verify the RTL text participates again.
- [ ] Verify `:dir()`, `:is()`, `:not()`, and ancestor `:has()` after mutations.
- [ ] Keep tests in root `css_test.go`; modify production code only for a reproduced mismatch.
- [ ] Track Go Test/Vet and CSS fuzz independently; CI failure/delay must not stop later stages.

## Implementation plan
1. Archive this plan before code changes.
2. Add focused comment/non-element and direction-boundary mutation coverage; only use node types supported by the current DOM parser.
3. Update master plan and roadmap.
4. Record exact-head Go Test/Vet and CSS fuzz when available.

## Progress
- [x] Plan archived before implementation.
- [ ] Add and run comment/non-element boundary regression.
- [ ] Record exact-head Go Test/Vet and CSS fuzz.
