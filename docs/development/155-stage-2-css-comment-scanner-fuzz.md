# Stage 155 — CSS comment scanner Fuzz and CI reliability

## Goal

Make CSS comment-removal fuzzing trustworthy and reproducible. Ensure the workflow actually invokes each named Go fuzz target, then fuzz comment scanning across malformed and escaped lexical boundaries.

## Planned work

- [x] Correct the Fuzz commands to use explicit `-run=^$` and `-fuzz=^TargetName$` arguments.
- [x] Add `FuzzCSSCommentRemovalDeterminism` in root `css_test.go`.
- [x] Cover quoted comment-like text, escaped delimiters, adjacent comments, line breaks, and unterminated comments.
- [x] Assert determinism, idempotence, and no output expansion.
- [ ] Verify each bounded target actually executes for 30 seconds and reports execution counts.
- [ ] Run cross-platform tests/vet and update Stage 153/154 closure records.

## Progress

- [x] Added comment scanner Fuzz seeds and deterministic/idempotent invariants in root `css_test.go`.
- [x] Corrected relative-selector and custom-property Fuzz command syntax.
- [x] Added a dedicated bounded comment-removal Fuzz job step.
- [ ] Verify the corrected workflow run and inspect logs for target names, duration, and execution counts.
- [ ] Complete cross-platform Go tests/vet.

## Findings

The previous workflow command text was malformed: the empty `-run` expression and `-fuzz` expression were not passed as distinct Go test flags. The corrected command now visibly invokes each named target.

The first valid comment-scanner Fuzz run found that comment deletion can join a slash before a comment with a star after it, producing a new `/*` sequence. Requiring comment stripping to be idempotent was an invalid invariant: the stylesheet parser was stripping the already-preprocessed declaration body a second time. The parser now has a single-pass stylesheet path (`parseCSSDeclarationsWithoutCommentRemoval`) while the inline-style entry point retains its own one-time preprocessing. A regression covers both paths.

## Validation

Pending exact-head CI and bounded Fuzz execution.


## Implementation update

- [x] Avoided double comment stripping for stylesheet declaration bodies while retaining one-time comment removal for inline styles.
- [x] Added regression coverage for a delimiter sequence formed across a removed comment.
- [ ] Re-run Fuzz and full cross-platform CI after the parser refactor.
