# Stage 216 — Document and Element collection helpers

## Goal

Add convenient tag-name and class-name collection queries while preserving document order and the existing DOM wrapper conventions.

## Plan and progress

- [x] Audit `Document.GetElementByID`, `QuerySelectorAll`, and the existing tree traversal helper.
- [ ] Add root `document_test.go` tests for tag-name lookup, multi-class matching, order, descendant-only scope, and empty queries.
- [ ] Implement `Document.GetElementsByTagName` and `Document.GetElementsByClassName`.
- [ ] Implement descendant-scoped `Element.GetElementsByTagName` and `Element.GetElementsByClassName`.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API contract

- Tag-name matching is ASCII case-insensitive and supports `*` for all descendant elements.
- Class-name lookup accepts one or more ASCII-whitespace-separated tokens and requires every token to be present.
- Document methods return matches in document order.
- Element methods search descendants only and do not include the receiver itself.
- Empty/whitespace-only class names return an empty result; invalid receivers return nil.
- Results are fresh slices containing lightweight wrappers around the matching nodes.
- All DOM tests remain in root `document_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
