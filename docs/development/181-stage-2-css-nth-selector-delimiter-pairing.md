# Stage 181 — CSS nth-child selector-list delimiter pairing

## Goal

Make `splitCSSNthOfArgument` recognize the `of` separator only at the top level of a correctly nested selector argument.

## Audit findings

- `splitCSSNthOfArgument` used independent parenthesis and square-bracket counters.
- Crossed closers could decrement a non-innermost counter, temporarily making the scanner believe it had returned to top level.
- This could allow the helper to identify `of` in malformed nested selector text. Downstream parsing may reject some such inputs, but the boundary scanner should enforce nesting itself.
- CSS strings in attribute selectors and escaped delimiter bytes must remain opaque to delimiter tracking.

## Plan

1. Replace the two independent counters with a typed delimiter stack.
2. Require `)` and `]` to match the innermost opener; reject unmatched/crossed closers.
3. Recognize `of` only when the stack is empty.
4. Preserve escape handling and quoted attribute values.
5. Add colocated direct helper tests for valid quoted delimiters and malformed crossed nesting.
6. Verify exact-head Go tests/vet and CSS Fuzz; CI is non-blocking.

## Progress

- [x] Audit nth argument splitter and identify crossed-closer counter desynchronization.
- [x] Convert to typed delimiter stack.
- [x] Reject mismatched and unmatched closing delimiters.
- [x] Add valid quoted-closer and malformed nesting regressions in root `css_test.go`.
- [ ] Verify exact-head Go tests/vet and CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Pending CI for test commit `c195538fa796b9bacb96a65a9ba043a6a82eecfe`.
