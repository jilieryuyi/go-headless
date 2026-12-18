# Stage 134 — CSS `:has()` long-chain negative backtracking

## Goal

Complement Stage 133's successful long descendant-chain case with a negative case that forces the relative matcher to exhaust available ancestor candidates without finding the first compound.

## Plan

- [x] Add a focused negative matcher regression in root `css_test.go`.
- [x] Keep CSS `:has()` tests together in the root CSS test file.
- [ ] Verify regular CI on Ubuntu, Windows, and macOS.
- [ ] Verify the bounded relative-selector fuzz workflow.
- [ ] Review runtime before increasing the chain size or changing matcher implementation.

## Implementation

Added `TestCSSHasRelativeDescendantMatcherRejectsInsufficientLongChains`. It creates 96 nested `.node` elements and asks for a relative selector whose leftmost compound is `.missing`, followed by repeated `.node` compounds. The matcher must reject the selector despite the long matching suffix.

The test intentionally uses a smaller chain than Stage 133 because negative descendant backtracking explores ancestor alternatives for multiple candidates. It is a correctness boundary, not a benchmark. No production matcher or memo-cache code was changed.

## Verification

The source commit is `40e0c11c3d1972d9bdab948d0b8c04599137b801`. Cross-platform CI and bounded fuzz results are pending.

## Follow-up

Use CI runtime and any reproducible profile to decide whether further stress coverage is warranted. Keep correctness tests bounded and avoid introducing timing-sensitive assertions.
