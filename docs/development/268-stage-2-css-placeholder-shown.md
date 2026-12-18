# Stage 268 — CSS `:placeholder-shown` static matching

## Goal

Implement the already-parsed `:placeholder-shown` pseudo-class using static markup state: supported input types and textarea with a placeholder attribute and empty current/default value match; unsupported controls and non-empty values do not.

## Plan and progress

- [x] Audit normalization and matcher paths; parser accepts the pseudo-class but matching currently falls through.
- [ ] Add matcher behavior for supported input types and textarea.
- [ ] Add colocated positive, negative, and `:not()` composition tests in `css_placeholder_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.
