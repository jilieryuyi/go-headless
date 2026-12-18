# Stage 133 — CSS `:has()` long relative-selector chain boundaries

## Goal

Exercise the recursive backtracking path in `matchesCSSRelativeSelector` with a long descendant-combinator chain. The existing deep-DOM traversal test validates the outer iterative candidate traversal, but it does not stress recursive matcher depth.

## Plan

- [x] Add a focused 2,048-compound descendant-chain regression test in root `css_test.go`.
- [x] Keep the test beside the other CSS `:has()` matcher tests.
- [x] Verify the source commit on Ubuntu and Windows through the regular CI workflow; macOS remains queued.
- [x] Verify the bounded relative-selector fuzz step on the same source commit; the fuzz step completed successfully (job finalization was still in progress at the last check).
- [ ] Record any observed stack, correctness, or runtime issue before changing production matcher implementation.

## Implementation

Added `TestCSSHasRelativeDescendantMatcherHandlesLongSelectorChains`. It builds a 2,048-level nested element chain and a matching relative selector containing 2,048 `.node` compounds followed by `.target`. The selector necessarily uses descendant combinators, exercising the recursive memoized matcher rather than the child/adjacent linear fast path.

No production code or memo-cache capacity was changed: this is a boundary/stress test, not evidence for an implementation change.

## Verification

The test was committed to `main`; CI and bounded fuzz results are pending. Do not treat this stage as verified until the source-commit runs complete.

## Follow-up

If the stress case exposes excessive runtime or stack growth, capture a reproducible benchmark/profile before deciding whether to replace recursive backtracking with an explicit frame stack. Preserve the current matcher semantics and memo-state behavior.

## CI update

For source commit `f13f235268923c0d6a67be1acbdfd7a8ae85437c`, regular CI run [50219547728](https://github.com/jilieryuyi/go-headless/actions/runs/50219547728) reports Ubuntu and Windows test/vet steps successful; macOS remains queued. Fuzz run [50219547726](https://github.com/jilieryuyi/go-headless/actions/runs/50219547726) reports its dedicated 30-second fuzz step successful; job finalization was still in progress at the last poll.
