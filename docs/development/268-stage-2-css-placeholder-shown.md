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

## Progress update

- [x] Added `isCSSPlaceholderShown` for input types text/search/url/tel/email/password/number and textarea.
- [x] Require the placeholder attribute and an empty input value or empty textarea text value.
- [x] Exclude unsupported input types, absent placeholders, and non-empty values.
- [x] Added colocated tests in `css_placeholder_test.go`, including `:not(:placeholder-shown)` composition.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [2bcf07013f54694dd253497f0fa682847c616e97](https://github.com/jilieryuyi/go-headless/commit/2bcf07013f54694dd253497f0fa682847c616e97).
Test commit: [d8cbc8e7d4e8652460bf0edcd2379d32c9405a1b](https://github.com/jilieryuyi/go-headless/commit/d8cbc8e7d4e8652460bf0edcd2379d32c9405a1b).
