# Stage 214 — Element.matches() and closest()

## Goal

Expose element-scoped selector matching and ancestor lookup using the repository's existing selector subset, without duplicating selector parsing logic.

## Plan and progress

- [x] Audit `Document.QuerySelectorAll` and identify the reusable selector-chain predicate.
- [x] Add colocated root `document_test.go` tests for self matching, descendant-chain matching, ancestor traversal, no-match behavior, invalid selectors, and invalid receivers.
- [x] Implement `Element.Matches(string) bool` and `Element.Closest(string) *Element`.
- [x] Reuse `selectorChainPredicate` so element APIs and document queries share the same supported selector grammar.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API contract

- `Matches` evaluates the selector against the element itself.
- `Closest` checks the element first, then each element ancestor, returning the nearest match.
- Both APIs use the same selector subset as `Document.QuerySelectorAll`.
- Invalid or unsupported selectors and invalid receivers return false/nil, consistent with the existing query API's non-error behavior.
- DOM tests remain in root `document_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.


## Implementation update

- Added `Element.Matches(selector string) bool`.
- Added `Element.Closest(selector string) *Element`, checking the current element before walking ancestors.
- Both APIs reuse `selectorChainPredicate` and therefore deliberately share the existing `Document.QuerySelectorAll` selector subset.
- Added three tests in root `document_test.go` covering self and ancestor matching, nearest match, unsupported selectors, and invalid receivers.
- Test commit: `bb720940c339decd495c5d6b3f5ae1b99e6d7156`.
- Implementation commit: `ca76b83a009fb2e4e8f1d57728a5e18ad2ee24cb`.
- Exact-head Go CI run [50282453126](https://github.com/jilieryuyi/go-headless/actions/runs/50282453126): Ubuntu full tests/vet passed; Windows is in progress and macOS remains queued.
