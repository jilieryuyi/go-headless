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
- [x] Implement stylesheet prelude state and ignore late @namespace declarations (`76a0803`).
- [x] Add colocated late-declaration, import ordering, and multiple-style-element isolation regressions (`d8d2729`, `fd0fabf`).
- [x] Verify exact-head Go CI run 50334859778: Ubuntu and Windows tests/vet passed; macOS remains queued. CSS fuzz run 50334611617 passed.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

IMPLEMENTATION AND REGRESSION TESTS COMMITTED; Ubuntu/Windows and CSS fuzz validated; macOS remains queued.


## Substage 376A — namespace prelude enforcement

- Accept @namespace declarations only while the stylesheet remains in its prelude; @charset and @import statements may precede them.
- Ignore namespace declarations appearing after a style rule or other non-prelude rule.
- Keep separate style elements' prefix mappings isolated through collectCSSRules.
- Colocated tests cover late prefix redeclarations, @import-before-@namespace ordering, and conflicting prefixes in separate style elements (d8d2729, fd0fabf).
- Exact-head Go CI run 50334859778 passed Ubuntu and Windows tests/vet; macOS remains queued. CSS fuzz run 50334611617 completed successfully.
