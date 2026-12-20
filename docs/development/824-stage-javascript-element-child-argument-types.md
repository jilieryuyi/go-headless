# Stage 824 — JavaScript Element child-node argument type safety

**Status: planned; implementation not started**

## Context

Stages 821–823 added required-argument checks to DOMTokenList, Element, and Document methods. A further audit of `javascript.go` found that `Element.appendChild` and `Element.removeChild` pass `elementFromValue` results directly into Go DOM methods. The conversion currently returns nil for null, undefined, and non-Element objects, so malformed JavaScript values can reach DOM operations as nil instead of being rejected at the JavaScript boundary.

## Scope

- Validate appendChild/removeChild arguments as bridge-backed Element references before invoking Go DOM methods.
- Throw JavaScript TypeError for null, undefined, primitives, and foreign objects.
- Ensure invalid arguments do not mutate the DOM or emit OnChange.
- Preserve valid appendChild/removeChild behavior and returned child identity.
- Add Page.Eval integration regressions in root page_test.go.

## Acceptance criteria

- [ ] Invalid child arguments produce JavaScript TypeError for appendChild and removeChild.
- [ ] Invalid arguments do not mutate the tree or emit OnChange.
- [ ] Valid child append/remove operations retain behavior and identity.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Local test and exact-head Actions outcomes are recorded honestly; CI does not gate subsequent work.

## Execution plan

1. Add a bridge-local Element argument validator that checks the JavaScript value against the bridge node map and raises TypeError for unsupported values.
2. Apply validation before appendChild/removeChild call into the Go DOM layer.
3. Add tests for null, undefined, primitive, foreign object, no mutation/notifications, and valid append/remove.
4. Run focused/full/race tests and vet where available; inspect Actions independently.
5. Update this stage, master plan, and roadmap with progress and verification status.

## Progress log

- 2026-12-20: Audited `elementFromValue`; it returns nil for null/undefined and non-bridge objects. Both child mutation methods currently pass that result directly to the Go DOM API.
