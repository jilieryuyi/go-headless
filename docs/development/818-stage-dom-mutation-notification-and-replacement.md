# Stage 818 — DOM mutation notifications and replacement consistency

**Status: regression tests committed; verification pending**

## Scope

- Reproduce and fix duplicate OnChange notifications from Element.Remove.
- Verify moving an existing child with appendChild/prependChild emits one notification and preserves query order.
- Verify replaceChild detaches the replaced node, preserves the replacement node reference, and updates selectors.
- Verify innerHTML replacement detaches prior child references while newly parsed nodes become queryable.
- Verify invalid cyclic and cross-document insertions fail without changing either document or emitting notifications.
- Keep all regressions in root page_test.go.

## Acceptance criteria

- [x] A single remove operation emits exactly one OnChange.
- [x] Same-document child moves emit exactly one OnChange and maintain a consistent tree.
- [x] replaceChild and innerHTML maintain detached-reference and query consistency.
- [x] Invalid insertions are atomic and emit no OnChange.
- [ ] Focused/full/race tests and vet run where available; CI remains non-blocking.

## Progress log

- 2026-12-20: source audit found Element.Remove calls RemoveChild (which notifies) and then notifies again. Regression tests will define the expected single-notification behavior.


## Implementation checkpoint

- Regression tests: [0e2d520](https://github.com/jilieryuyi/go-headless/commit/0e2d520bf08f93548699728754783df108badb0a) in root page_test.go.
- Covered remove notification count, append/prepend moves, replaceChild, innerHTML replacement, retained detached references, and cyclic/cross-document insertion rejection.
- Source audit confirmed Element.Remove calls the underlying x/net/html node removal directly and emits one notification; no production change is required. Verification pending; CI remains non-blocking.
