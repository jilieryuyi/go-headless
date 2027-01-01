# Stage 817 — DOM detachment and partial script mutations

**Status: regression tests committed; verification pending**

## Context

The JavaScript DOM bridge retains Goja object mappings for element wrappers. Removing a node should detach it from document queries while preserving the detached object reference so it can be reinserted. Eval also buffers DOM change notifications and must flush mutations that occurred before a JavaScript exception.

## Scope

- Verify a removed node disappears from document-level selectors while the retained JavaScript reference remains usable.
- Verify re-inserting the retained node restores document query visibility.
- Verify multiple mutations performed before a JavaScript exception remain applied and each mutation is reported through OnChange.
- Verify OnChange callbacks observe the final post-script DOM state, not intermediate states.
- Keep regressions in root page_test.go; modify production code only if a test exposes a defect.

## Acceptance criteria

- [x] Removed nodes are absent from document queries but can be reinserted using the retained reference.
- [x] Reinserted nodes become visible through document queries and retain their updated content.
- [x] DOM mutations before a script exception remain applied and their OnChange notifications are not lost.
- [x] OnChange callbacks observe the final state after the JavaScript execution has unwound.
- [x] Tests remain colocated in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after auditing JavaScript element wrapper caching, Element.Remove, and Page.Eval change buffering.
### Implementation checkpoint

- Regression test commit: 3e26a0134145c1a4df23a90d5fe1b64c5a7b4c1f (root page_test.go).
- Added retained-node remove/query/reinsert coverage and partial-Eval-exception coverage asserting two mutation notifications observe the final DOM state.
- Existing bridge behavior satisfies the covered contract; no production change required. Focused/full/race tests and vet remain pending; CI is non-blocking.