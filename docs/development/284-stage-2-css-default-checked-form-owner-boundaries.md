# Stage 284 — Default submitter and checked-state selector boundaries

## Goal

Expand static regression coverage for `:default` and `:checked`, focusing on submit-button selection by form owner and explicit `form` association, plus the distinction between checked inputs and selected options.

## Plan and progress

- [x] Review existing `:default` and `:checked` coverage in `css_test.go` and matcher helpers.
- [ ] Add colocated tests in `css_default_state_test.go`.
- [ ] Verify first submitter selection per form owner, including disabled first submitters.
- [ ] Verify external controls associated through `form` attributes and isolation between form owners.
- [ ] Verify `:default` applicability for submit/image inputs, buttons, checkbox/radio checked attributes, and selected options.
- [ ] Verify `:checked` excludes non-checkbox/radio inputs and non-option elements with similarly named attributes.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head CI on Linux, macOS, and Windows.

## Scope notes

The tests target static content attributes and parsed form ownership only. Runtime checkedness, script-driven state, and form submission behavior are out of scope.

## Status

- Plan recorded; regression tests pending.
