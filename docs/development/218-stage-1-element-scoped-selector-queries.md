# Stage 218 — Element-scoped selector queries

## Goal

Expose subtree-scoped selector queries on Element, using exactly the same selector grammar and matching predicate as Document queries.

## Plan and progress

- [x] Audit Document.QuerySelector / QuerySelectorAll and the shared selector-chain matcher.
- [ ] Add root `document_test.go` tests for scoped matching, receiver exclusion, document order, invalid selectors, and empty results.
- [ ] Implement `Element.QuerySelector(selector string) *Element`.
- [ ] Implement `Element.QuerySelectorAll(selector string) []*Element`.
- [ ] Reuse `selectorChainPredicate` and the shared element traversal helper.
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
