# Stage 254 — CSS :indeterminate radio groups

## Goal

Extend the static `:indeterminate` matcher to radio inputs, using radio-group membership rather than testing each input in isolation.

## Plan and progress

- [x] Inspect existing input type, attribute, tree traversal, and form-control helpers.
- [x] Group radio inputs by non-empty name, tree root, and form owner.
- [x] Respect ancestor form association and explicit `form` attribute association.
- [x] Treat a group as indeterminate only when no member has a `checked` attribute.
- [x] Add colocated tests for same-name grouping, checked members, different names/forms, missing form owners, and empty names.
- [ ] Run focused/full tests, vet, and cross-platform CI.
- [ ] Review behavior against HTML form-owner edge cases and record any limitations.

## Scope and limitations

This is a static-markup approximation. It observes the `checked` content attribute, not a runtime-mutated checkedness/dirty-checkedness IDL state. Tree-root traversal models the currently supported parsed DOM tree; shadow DOM and dynamic form-owner reassociation are not represented by this parser.

## Files

- `css.go`: radio-group form-owner resolution and `:indeterminate` matching.
- `css_indeterminate_test.go`: colocated radio-group regressions.
- `docs/development/254-stage-2-css-indeterminate-radio-groups.md`: this plan and progress record.

## Verification

- Implementation and tests committed; local Go execution is unavailable in this GitHub-only editing session.
- Exact-head CI validation: pending.

## Status

- Implementation and regression tests committed; validation pending.
