# Stage 140 — CSS `:has()` escaped identifiers and attribute comma boundaries

## Goal

Exercise escaped identifier delimiters and commas inside quoted attribute-selector values while nested functional selectors are parsed and serialized.

## Plan

- [x] Add a relative selector combining an attribute selector with a nested `:is()` list.
- [x] Include an escaped comma in an identifier and commas in quoted attribute values.
- [x] Assert successful parsing and serialize/parse round-trip.
- [x] Assert malformed attribute and function delimiter boundaries are rejected.
- [x] Verify regular CI on Ubuntu, macOS, and Windows (run [50243027819](https://github.com/jilieryuyi/go-headless/actions/runs/50243027819)).
- [ ] Verify bounded relative-selector Fuzz workflow (run [50243027753](https://github.com/jilieryuyi/go-headless/actions/runs/50243027753); still running at the latest check).

## Implementation

Added `TestCSSHasEscapedIdentifiersAndAttributeCommas` to root `css_test.go`. Extended the relative-selector Fuzz seed corpus with the escaped identifier and quoted attribute-value case.

No production parser code was changed; this stage adds focused regression coverage for tokenizer delimiter handling.

## Verification

The source test is committed on `main`. Exact-head CI and bounded Fuzz results are pending.

## Follow-up

Continue keeping CSS parser tests and fuzz seeds together in root `css_test.go`. Expand coverage only around grammar boundaries that can be represented as valid or explicitly malformed CSS input.
