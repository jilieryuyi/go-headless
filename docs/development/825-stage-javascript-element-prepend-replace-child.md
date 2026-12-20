# Stage 825 — JavaScript Element prependChild and replaceChild bridge

**Status: planned; implementation not started**

## Context

The Go Element API already implements `PrependChild` and `ReplaceChild`, including ownership checks, cycle prevention, direct-child validation, and mutation notifications. The JavaScript Element bridge currently exposes only appendChild/removeChild, leaving these existing DOM mutation capabilities inaccessible to page scripts.

## Scope

- Expose `Element.prependChild(child)` through the JavaScript bridge.
- Expose `Element.replaceChild(newChild, oldChild)` through the JavaScript bridge.
- Validate required argument counts and bridge-backed Element values before invoking Go methods.
- Return the inserted child for prependChild and the replaced child for replaceChild.
- Preserve the Go DOM layer's ownership, hierarchy, and direct-child validation.
- Add Page.Eval integration regressions in root page_test.go.

## Acceptance criteria

- [ ] prependChild inserts at the beginning and returns the inserted child identity.
- [ ] replaceChild replaces only a direct child and returns the replaced child identity.
- [ ] Missing or non-Element arguments throw TypeError before mutation.
- [ ] Failed replacement does not alter the tree or emit OnChange.
- [ ] Successful operations emit one OnChange notification each.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Local tests and exact-head Actions outcomes are recorded; CI remains non-blocking.

## Execution plan

1. Add the two JavaScript bridge methods using the Stage 824 Element argument validator.
2. Add integration coverage for ordering, identity, missing/wrong argument types, invalid old-child handling, and notification counts.
3. Run focused/full/race tests and vet where available; inspect Actions independently.
4. Update this stage, master plan, and roadmap.

## Progress log

- 2026-12-20: Confirmed `document.go` already implements Element.PrependChild and Element.ReplaceChild; the JavaScript bridge does not expose either method.
