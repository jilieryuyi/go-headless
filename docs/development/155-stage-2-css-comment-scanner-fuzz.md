# Stage 155 — CSS comment scanner Fuzz and CI reliability

## Goal

Make CSS comment-removal fuzzing trustworthy and reproducible. Ensure the workflow actually invokes each named Go fuzz target, then fuzz comment scanning across malformed and escaped lexical boundaries.

## Planned work

- [x] Correct the Fuzz commands to use explicit `-run=^$` and `-fuzz=^TargetName$` arguments.
- [x] Add `FuzzCSSCommentRemovalDeterminism` in root `css_test.go`.
- [x] Cover quoted comment-like text, escaped delimiters, adjacent comments, line breaks, and unterminated comments.
- [x] Assert deterministic output for repeated calls on the same input and no output expansion; do not require idempotence across repeated comment-removal passes.
- [ ] Verify each bounded target actually executes for 30 seconds and reports execution counts.
- [ ] Run cross-platform tests/vet and update Stage 153/154 closure records.

## Progress

- [x] Added comment scanner Fuzz seeds and deterministic/idempotent invariants in root `css_test.go`.
- [x] Corrected relative-selector and custom-property Fuzz command syntax.
- [x] Added a dedicated bounded comment-removal Fuzz job step.
- [x] Verified all three named targets ran for 30 seconds with execution counts in [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316): `:has()` 481,800; comment removal 437,756; custom-property graph 72,572.
- [ ] Complete cross-platform Go tests/vet.

## Findings

The previous workflow command text was malformed: the empty `-run` expression and `-fuzz` expression were not passed as distinct Go test flags. The corrected command now visibly invokes each named target.

The first valid comment-scanner Fuzz run found that comment deletion can join a slash before a comment with a star after it, producing a new `/*` sequence. Requiring comment stripping to be idempotent was an invalid invariant: the stylesheet parser was stripping the already-preprocessed declaration body a second time. The parser now has a single-pass stylesheet path (`parseCSSDeclarationsWithoutCommentRemoval`) while the inline-style entry point retains its own one-time preprocessing. A regression covers both paths.

## Validation

- [x] All three bounded Fuzz targets passed in [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316).
- [ ] Full tests/vet for the parser single-pass refactor and corrected regression expectation are pending [Go run 50252602183](https://github.com/jilieryuyi/go-headless/actions/runs/50252602183).


## Implementation update

- [x] Avoided double comment stripping for stylesheet declaration bodies while retaining one-time comment removal for inline styles.
- [x] Added regression coverage for a delimiter sequence formed across a removed comment.
- [ ] Re-run Fuzz and full cross-platform CI after the parser refactor.


## Fuzz finding and parser correction

The first correctly invoked comment-removal Fuzz run, [50252325609](https://github.com/jilieryuyi/go-headless/actions/runs/50252325609), exposed an invalid idempotence assumption: deleting a comment can join a slash before the comment with a star after it, creating a new `/*` sequence. The failure was not nondeterministic output; it demonstrated that applying the comment stripper twice can reinterpret a delimiter sequence created by the first pass.

Production fix `4893ca2fd9b7`: stylesheet parsing now removes comments once at the stylesheet boundary and calls `parseCSSDeclarationsWithoutCommentRemoval` for the already-preprocessed declaration body. Inline style parsing retains its own single comment-removal pass. Regression commit `85050b874478` adds `TestCSSStylesheetCommentsAreRemovedOnlyOnce` for both stylesheet and inline-style paths.

The Fuzz invariant now checks deterministic output for identical input and that comment removal does not expand the input. It intentionally does not require applying comment removal twice to be idempotent.

The Fuzz workflow was restored with explicit quoted `-run` and `-fuzz` expressions in commit `3fa27de0802e`. Exact-head three-target Fuzz run [50252602136](https://github.com/jilieryuyi/go-headless/actions/runs/50252602136) is in progress. Cross-platform Go CI [50252602183](https://github.com/jilieryuyi/go-headless/actions/runs/50252602183): Ubuntu and Windows passed; macOS is pending.
