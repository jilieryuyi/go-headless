# Stage 218 — Element-scoped selector queries

## Goal

Expose subtree-scoped selector queries on Element, using exactly the same selector grammar and matching predicate as Document queries.

## Plan and progress

- [x] Audit Document.QuerySelector / QuerySelectorAll and the shared selector-chain matcher.
- [x] Add root `document_test.go` tests for scoped matching, receiver exclusion, document order, invalid selectors, and empty results.
- [x] Implement `Element.QuerySelector(selector string) *Element`.
- [x] Implement `Element.QuerySelectorAll(selector string) []*Element`.
- [x] Reuse `selectorChainPredicate` and the shared element traversal helper.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API contract

- Queries are scoped to descendants of the receiver; the receiver itself is never included.
- `QuerySelector` returns the first matching descendant in document order.
- `QuerySelectorAll` returns all matching descendants in document order.
- The supported selector subset is identical to `Document.QuerySelectorAll`: simple selectors, same-element compounds, and descendant chains.
- Empty, invalid, or unsupported selectors return nil.
- Invalid receivers return nil.
- All tests remain in root `document_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.


## Implementation update

- Added `Element.QuerySelector` and `Element.QuerySelectorAll`.
- Queries search descendants only and exclude the receiver itself.
- Both methods reuse `selectorChainPredicate` and `collectElements`, keeping selector grammar and document-order traversal consistent with Document queries.
- Added three tests in root `document_test.go` for self-exclusion, descendant scope, document order, ancestor-chain matching, invalid selectors, and invalid receivers.
- Test commit: `eba57f9766cdb5eddff8aef86cf827b417a2f831`.
- Implementation commit: `ed3863f1f8f961f648deb8557ea8c005dc346cce`.
- Exact implementation-head Go CI run [50283848005](https://github.com/jilieryuyi/go-headless/actions/runs/50283848005): Ubuntu tests/vet passed; Windows tests/vet passed (job cleanup was finishing at last check); macOS remains queued.
