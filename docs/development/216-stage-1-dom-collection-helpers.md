# Stage 216 — Document and Element collection helpers

## Goal

Add convenient tag-name and class-name collection queries while preserving document order and the existing DOM wrapper conventions.

## Plan and progress

- [x] Audit `Document.GetElementByID`, `QuerySelectorAll`, and the existing tree traversal helper.
- [x] Add root `document_test.go` tests for tag-name lookup, multi-class matching, order, descendant-only scope, and empty queries.
- [x] Implement `Document.GetElementsByTagName` and `Document.GetElementsByClassName`.
- [x] Implement descendant-scoped `Element.GetElementsByTagName` and `Element.GetElementsByClassName`.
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


## Implementation update

- Added document- and element-scoped `GetElementsByTagName` and `GetElementsByClassName`.
- Tag lookup is case-insensitive and supports the `*` wildcard.
- Class lookup requires every requested token and uses HTML ASCII whitespace, not broader Unicode whitespace.
- Element-scoped queries exclude the receiver itself; all results preserve document order.
- Added five tests in root `document_test.go` covering wildcard/tag lookup, multi-token matching, order, scope, empty inputs, and non-ASCII whitespace.
- Test commit: `4205f95df8fb2b6c98165014a753e532ba0ede92`.
- Implementation commit: `33ecf82fa9bb300e88dfd5cf7f6a87a8f65e78b2`.
- Initial implementation-head run [50283178360](https://github.com/jilieryuyi/go-headless/actions/runs/50283178360) failed only in the shared Stage 215 navigation test, whose assertions still compared wrapper pointers; no collection-helper assertion failed before the suite stopped.
- Updated the shared navigation assertions to compare underlying node identity (commit `8cf82804e75ecd3488b11843efd9a604b286c6cc`). Exact-fix Go CI run [50283317511](https://github.com/jilieryuyi/go-headless/actions/runs/50283317511): Ubuntu tests/vet passed; Windows tests/vet passed (job cleanup was finishing at last check); macOS remains queued.
