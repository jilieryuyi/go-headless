# Stage 136 — CSS `:has()` valid long relative-selector boundaries

## Goal

Complement Stage 135's malformed-chain rejection coverage with a valid long-chain acceptance regression. This guards against over-restrictive parser behavior at the same input scale.

## Plan

- [x] Build a 1,024-compound descendant relative selector.
- [x] Assert that `parseCSSRelativeSelectorList` accepts the input.
- [x] Assert that the input is represented as exactly one relative selector.
- [ ] Verify exact-head regular CI on Ubuntu, macOS, and Windows.
- [ ] Verify the bounded relative-selector Fuzz workflow.

## Implementation

Added `TestCSSHasAcceptsLongValidRelativeSelectorChains` to root `css_test.go`. The test constructs 1,024 `.node` compounds separated by descendant combinator whitespace, then checks successful parsing and a single selector-list entry.

This is parser acceptance coverage only. It does not change production code or make assumptions about matching cost, memory use, or timing.

## Verification

The source change is committed on `main`. Exact-head CI and bounded fuzz results are pending.

## Follow-up

Keep the paired valid/invalid long-chain tests together in `css_test.go`. Only change parser implementation if the new regression or fuzzing exposes a reproducible defect.
