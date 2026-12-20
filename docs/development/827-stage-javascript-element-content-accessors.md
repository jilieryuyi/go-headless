# Stage 827 — JavaScript Element textContent and innerHTML accessors

**Status: planned; implementation not started**

## Context

The Go Element API already implements TextContent/SetTextContent and InnerHTML/SetInnerHTML, but javascript.go does not expose these as JavaScript properties. Page scripts therefore cannot read or update an element's content through the familiar property interface.

## Scope

- Expose Element.textContent as a readable/writable JavaScript accessor.
- Expose Element.innerHTML as a readable/writable JavaScript accessor.
- Delegate writes to the existing Go setters; propagate errors as JavaScript errors.
- Preserve text escaping versus HTML fragment parsing semantics.
- Verify identical writes are no-ops and do not emit redundant OnChange notifications.
- Add Page.Eval integration regressions in root page_test.go.

## Acceptance criteria

- [ ] textContent reads descendant text and writes literal text, escaping markup on serialization.
- [ ] innerHTML reads serialized child markup and writes parsed HTML fragments.
- [ ] Identical writes do not emit additional change notifications.
- [ ] DOM queries and child collections reflect the updated content.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Local and exact-head Actions verification is recorded honestly; CI remains non-blocking.

## Execution plan

1. Add JavaScript accessors in jsDOMBridge.elementValue using the existing Go Element methods.
2. Add Page.Eval tests for reads, writes, escaping, fragment parsing, and notification counts.
3. Run focused/full/race tests and vet where available; inspect Actions independently.
4. Update this stage, master plan, and roadmap.

## Progress log

- 2026-12-20: Confirmed Go Element content APIs exist in document.go; JavaScript bridge currently exposes neither property.
