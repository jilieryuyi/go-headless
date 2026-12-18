# Stage 214 — Element.matches() and closest()

## Goal

Expose element-scoped selector matching and ancestor lookup using the repository's existing selector subset, without duplicating selector parsing logic.

## Plan and progress

- [x] Audit `Document.QuerySelectorAll` and identify the reusable selector-chain predicate.
- [ ] Add colocated root `document_test.go` tests for self matching, descendant-chain matching, ancestor traversal, no-match behavior, invalid selectors, and invalid receivers.
- [ ] Implement `Element.Matches(string) bool` and `Element.Closest(string) *Element`.
- [ ] Reuse `selectorChainPredicate` so element APIs and document queries share the same supported selector grammar.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API contract

- `Matches` evaluates the selector against the element itself.
- `Closest` checks the element first, then each element ancestor, returning the nearest match.
- Both APIs use the same selector subset as `Document.QuerySelectorAll`.
- Invalid or unsupported selectors and invalid receivers return false/nil, consistent with the existing query API's non-error behavior.
- DOM tests remain in root `document_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
