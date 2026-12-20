# Stage 817 — DOM detachment and partial script mutations

**Status: planned**

## Context

The JavaScript DOM bridge retains Goja object mappings for element wrappers. Removing a node should detach it from document queries while preserving the detached object reference so it can be reinserted. Eval also buffers DOM change notifications and must flush mutations that occurred before a JavaScript exception.

## Scope

- Verify a removed node disappears from document-level selectors while the retained JavaScript reference remains usable.
- Verify re-inserting the retained node restores document query visibility.
- Verify multiple mutations performed before a JavaScript exception remain applied and each mutation is reported through OnChange.
- Verify OnChange callbacks observe the final post-script DOM state, not intermediate states.
- Keep regressions in root page_test.go; modify production code only if a test exposes a defect.

## Acceptance criteria

- [ ] Removed nodes are absent from document queries but can be reinserted using the retained reference.
- [ ] Reinserted nodes become visible through document queries and retain their updated content.
- [ ] DOM mutations before a script exception remain applied and their OnChange notifications are not lost.
- [ ] OnChange callbacks observe the final state after the JavaScript execution has unwound.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after auditing JavaScript element wrapper caching, Element.Remove, and Page.Eval change buffering.