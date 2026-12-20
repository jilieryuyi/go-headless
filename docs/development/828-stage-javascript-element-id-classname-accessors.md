# Stage 828 — JavaScript Element id and className accessors

**Status: planned; implementation not started**

## Context

The JavaScript Element bridge exposes attribute methods and classList, but does not expose the commonly used id and className properties. These can be implemented as thin accessors over the existing Go attribute API without introducing a second state store.

## Scope

- Expose Element.id as a readable/writable property backed by the id attribute.
- Expose Element.className as a readable/writable property backed by the class attribute.
- Preserve empty-string behavior when attributes are absent.
- Route writes through SetAttribute so DOM change notifications remain consistent.
- Add Page.Eval integration tests in root page_test.go.

## Acceptance criteria

- [ ] id/className reads reflect current attributes.
- [ ] Setting id/className updates getAttribute, selectors, and classList immediately.
- [ ] Repeating identical values does not emit redundant OnChange notifications.
- [ ] Removing the backing attribute through removeAttribute is reflected by the property getter.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Local and exact-head Actions verification is recorded honestly; CI remains non-blocking.

## Execution plan

1. Add id and className accessors in jsDOMBridge.elementValue using GetAttribute/SetAttribute.
2. Add Page.Eval regressions for read/write reflection, selector/classList synchronization, attribute removal, and notification counts.
3. Run focused/full/race tests and vet where available; inspect Actions independently.
4. Update this stage, master plan, and roadmap.

## Progress log

- 2026-12-20: Confirmed the bridge exposes attribute methods/classList but no id or className properties.
