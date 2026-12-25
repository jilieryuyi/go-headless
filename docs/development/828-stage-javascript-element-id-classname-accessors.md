# Stage 828 — JavaScript Element id and className accessors

**Status: implementation and regression tests committed; verification pending**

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


## Implementation checkpoint

- Regression test: [6b24209](https://github.com/jilieryuyi/go-headless/commit/6b2420922d3c9356cca74baf8767fdf8a8fb02ff) in root page_test.go.
- JavaScript bridge: [32a5531](https://github.com/jilieryuyi/go-headless/commit/32a5531edb08524f398ca4c66b570c4c661e01d5) in javascript.go.
- id/className are live accessors backed by the existing id/class attributes. Tests cover reads, writes, selector/classList reflection, attribute removal, and no-op notification counts.
- Local focused/full/race tests and vet have not been run in this session. Exact-head Actions result pending; CI remains non-blocking.
