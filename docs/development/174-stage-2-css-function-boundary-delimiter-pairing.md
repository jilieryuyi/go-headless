# Stage 174 — CSS function boundary delimiter pairing

## Goal

Require properly nested and matching simple-block delimiters while finding the end of a CSS function. The current independent depth counters can accept crossed delimiters such as `([)]`, even though CSS simple blocks must close in last-in-first-out order.

## Audit findings

- Stage 173 extended the shared `findCSSFunctionEnd` scanner to track parentheses, square brackets, and curly braces.
- It currently uses independent counters. This protects a closing parenthesis while any bracket/brace depth is nonzero, but does not ensure that a closer matches the most recently opened block.
- Crossed delimiter sequences can therefore be accepted and may cause the scanner to find a later, incorrect function boundary.
- Both CSS variable substitution and custom-property dependency extraction share this scanner, so a single stack-based correction protects both.

## Plan

1. Add root `css_test.go` regressions for crossed delimiters, unmatched closers, valid mixed nesting, strings, and escaped delimiters.
2. Replace independent counters with a typed delimiter stack in `findCSSFunctionEnd`.
3. Preserve quote and CSS escape handling.
4. Run Go tests/vet and bounded CSS Fuzz on the exact production head; CI remains non-blocking.

## Progress

- [x] Audited Stage 173 scanner and identified missing delimiter-type pairing.
- [ ] Add regression tests in root `css_test.go`.
- [ ] Implement typed delimiter stack.
- [ ] Validate exact production head and archive CI status.
