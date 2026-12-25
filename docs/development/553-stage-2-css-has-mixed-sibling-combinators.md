# Stage 553 — Mixed sibling combinator chains in :has()

## Goal
Verify `:has()` relative selectors correctly backtrack across mixed adjacent (`+`) and general (`~`) sibling combinators, including selector-list branches with different leading combinators.

## Scope
- Cover `+` followed by `~` where a later sibling is the final namespace-qualified target.
- Cover `~` followed by `+` where the target must immediately follow an intermediate sibling.
- Cover a nested `:is()` target and a `:has()` selector list mixing leading `+` and `~` branches.
- Include negative cases for wrong sibling order, non-adjacent `+` targets, and wrong namespaces.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Inspected `matchesCSSHas` region selection and `matchesCSSRelativeSelector` backtracking behavior for mixed combinators.
- [x] Added `TestCSSHasMixedSiblingCombinatorChains` with `+` then `~` and `~` then `+` chains.
- [x] Added nested `:is()` coverage and a selector list mixing leading `+` and `~` branches.
- [x] No production-code defect demonstrated; existing relative-selector backtracking is retained.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 554 regardless of CI queue/failure.

## Acceptance
- Mixed sibling combinator chains match only when every adjacency/order constraint is satisfied.
- Candidate subtree traversal does not incorrectly exclude valid mixed-leading selector-list branches.
- Namespace prefix matching remains exact through backtracking.

## Status
IMPLEMENTED; VALIDATION PENDING.

## Source correction
The appended Go test initially contained escaped raw-string delimiters. Both delimiters were corrected before CI validation.

## CI snapshot

- CSS relative-selector Fuzz run [50447130520](https://github.com/jilieryuyi/go-headless/actions/runs/50447130520), on test commit `53d1ade84911235a4d74a03e59dfa78585decceb`: **success**.
- Go run [50447130578](https://github.com/jilieryuyi/go-headless/actions/runs/50447130578), same test commit: **queued**.
- Stage validation remains pending until Go CI completes.
