# Stage 818 — DOM mutation notifications and replacement consistency

**Status: planned**

## Scope

- Reproduce and fix duplicate OnChange notifications from Element.Remove.
- Verify moving an existing child with appendChild/prependChild emits one notification and preserves query order.
- Verify replaceChild detaches the replaced node, preserves the replacement node reference, and updates selectors.
- Verify innerHTML replacement detaches prior child references while newly parsed nodes become queryable.
- Verify invalid cyclic and cross-document insertions fail without changing either document or emitting notifications.
- Keep all regressions in root page_test.go.

## Acceptance criteria

- [ ] A single remove operation emits exactly one OnChange.
- [ ] Same-document child moves emit exactly one OnChange and maintain a consistent tree.
- [ ] replaceChild and innerHTML maintain detached-reference and query consistency.
- [ ] Invalid insertions are atomic and emit no OnChange.
- [ ] Focused/full/race tests and vet run where available; CI remains non-blocking.

## Progress log

- 2026-12-20: source audit found Element.Remove calls RemoveChild (which notifies) and then notifies again. Regression tests will define the expected single-notification behavior.
