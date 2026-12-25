# Stage 284 — Default submitter and checked-state selector boundaries

## Goal

Expand static regression coverage for `:default` and `:checked`, focusing on submit-button selection by form owner and explicit `form` association, plus the distinction between checked inputs and selected options.

## Plan and progress

- [x] Review existing `:default` and `:checked` coverage in `css_test.go` and matcher helpers.
- [x] Add colocated tests in `css_default_state_test.go`.
- [x] Verify first submitter selection per form owner, including disabled first submitters.
- [x] Verify external controls associated through `form` attributes and isolation between form owners.
- [x] Verify `:default` applicability for submit/image inputs, buttons, checkbox/radio checked attributes, and selected options.
- [x] Verify `:checked` excludes non-checkbox/radio inputs and non-option elements with similarly named attributes.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head CI on Linux, macOS, and Windows.

## Scope notes

The tests target static content attributes and parsed form ownership only. Runtime checkedness, script-driven state, and form submission behavior are out of scope.

## Status

- Regression tests committed; CI validation pending.

Test commit: [9de9e8293f4c0c3df6c6c44e52f7d6861dfc66c1](https://github.com/jilieryuyi/go-headless/commit/9de9e8293f4c0c3df6c6c44e52f7d6861dfc66c1).
