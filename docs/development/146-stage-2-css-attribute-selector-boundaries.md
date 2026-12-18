# Stage 146 — CSS attribute-selector boundary audit

## Goal

Audit and harden the supported CSS attribute-selector parser boundaries used by ordinary selectors and `:has()` relative selectors. Preserve the current explicitly partial compatibility scope.

## Planned work

- [ ] Inspect attribute-selector tokenization and matching implementation before changing behavior.
- [ ] Add root `css_test.go` table-driven coverage for empty quoted/unquoted values and each supported attribute operator.
- [ ] Cover case-sensitivity flags and invalid/duplicate/trailing flag tokens; assert the documented supported behavior rather than assuming unsupported syntax.
- [ ] Cover escaped closing brackets, escaped quotes, and delimiter-looking bytes inside quoted values.
- [ ] Cover malformed/unclosed brackets and invalid operator/value combinations; verify invalid selectors are rejected without panic.
- [ ] Extend the existing CSS selector Fuzz seed corpus for newly identified edge cases.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`; verify exact-head cross-platform CI and bounded Fuzz before marking complete.

## Implementation constraints

- Keep all CSS selector and `:has()` tests in the root `css_test.go` beside the root CSS implementation.
- Do not change production parsing unless a regression test demonstrates a concrete defect.
- Do not broaden the public compatibility claim beyond the cases actually implemented and tested.

## Progress

<badge>PLANNED</badge> No implementation changes have been made for this stage yet. First action is source audit and focused test design.
