# Stage 376 — CSS namespace declaration ordering and stylesheet isolation

## Goal

Align stylesheet namespace declaration handling with CSS ordering rules and prove that namespace bindings cannot leak between separate style elements.

## Audit findings

- Stage 374 stores namespace bindings per parsed cssRule, but parseCSS currently accepts a later @namespace declaration after a qualified style rule and applies it to following rules.
- CSS namespace declarations belong in the stylesheet prelude, after permitted charset/import declarations and before other rules; late declarations should not rewrite the namespace environment.
- collectCSSRules parses each style element independently, but this isolation is not yet covered by a dedicated integration regression.

## Planned changes

- Track whether the stylesheet has passed the namespace declaration prelude.
- Permit @charset / @import prelude statements before @namespace; ignore late @namespace declarations after a style rule or other non-prelude rule.
- Keep namespace maps immutable per rule and isolated per style element.
- Update Stage 374's parser test so a late redeclaration is ignored rather than changing later selector resolution.
- Add colocated integration tests for multiple style elements with conflicting prefixes and for permitted import-before-namespace ordering.
- Run exact-head Go CI and CSS fuzzing; failures or queued jobs do not block Stage 377.

## Progress

- [x] Audit namespace prelude ordering and identify the late-declaration acceptance gap.
- [ ] Implement stylesheet prelude state and late-declaration rejection.
- [ ] Add colocated ordering and multi-style isolation regressions.
- [ ] Verify exact-head cross-platform Go CI and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; implementation has not started.
