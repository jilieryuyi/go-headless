# Stage 135 — CSS `:has()` malformed long relative-selector boundaries

## Goal

Check that the relative-selector parser rejects malformed combinator endings and transitions even when they follow a long otherwise-valid compound chain.

## Plan

- [x] Add a bounded 1,024-compound malformed-chain parser regression in root `css_test.go`.
- [x] Cover a trailing combinator and consecutive combinators.
- [x] Keep CSS parser/matcher tests together in the root CSS test file.
- [ ] Verify regular cross-platform CI on the source commit.
- [ ] Verify the bounded relative-selector fuzz workflow.
- [ ] Confirm malformed inputs fail closed without changing valid selector behavior.

## Implementation

Added `TestCSSHasRejectsLongMalformedRelativeSelectorChains`. It builds a 1,024-compound descendant selector prefix, then tests two invalid endings: a dangling child combinator and consecutive child/adjacent-sibling combinators. Both must be rejected by `parseCSSRelativeSelectorList`.

This exercises parser rejection after substantial token processing. It does not alter production code and does not make timing or memory assumptions.

## Verification

Source commit: `65ed30d7e1e6dc6faae84be81d914619ddef839b` (includes a wording-only clarification in the test failure message). CI and bounded fuzz results are pending.

## Follow-up

If parser stress reveals a correctness or resource issue, add a minimized regression before changing tokenization or normalization. Keep malformed-input behavior fail-closed.
