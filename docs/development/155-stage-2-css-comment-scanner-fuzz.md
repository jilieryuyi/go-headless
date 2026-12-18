# Stage 155 — CSS comment scanner Fuzz and CI reliability

## Goal

Make CSS comment-removal fuzzing trustworthy and reproducible. Ensure the workflow actually invokes each named Go fuzz target, then fuzz comment scanning across malformed and escaped lexical boundaries.

## Planned work

- [x] Correct the Fuzz commands to use explicit `-run=^$` and `-fuzz=^TargetName$` arguments.
- [x] Add `FuzzCSSCommentRemovalDeterminism` in root `css_test.go`.
- [x] Cover quoted comment-like text, escaped delimiters, adjacent comments, line breaks, and unterminated comments.
- [x] Assert deterministic output for repeated calls on the same input and no output expansion; do not require idempotence across repeated comment-removal passes.
- [x] Verify each bounded target actually executes for 30 seconds and reports execution counts.
- [x] Run cross-platform tests/vet and update Stage 153/154 closure records (prior stage validation archived); latest parser-refactor cross-platform CI is pending macOS.

## Progress

- [x] Added comment scanner Fuzz seeds and deterministic/no-expansion invariants in root `css_test.go`.
- [x] Corrected the workflow so the three named Fuzz targets are invoked with distinct arguments.
- [x] Added a dedicated bounded comment-removal Fuzz step.
- [x] Fixed stylesheet parsing to remove comments once at the stylesheet boundary; inline styles retain their own one-time preprocessing.
- [x] All three targets passed for 30 seconds in [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316): relative selectors 481,800 executions; comment removal 437,756; custom-property graph 72,572.
- [ ] Complete cross-platform Go tests/vet for the parser refactor and corrected regression expectation; Ubuntu and Windows passed, macOS is queued.

## Findings

The old workflow command syntax did not pass the empty test filter and fuzz target as separate arguments; green runs therefore did not prove the fuzz targets had run. The workflow now uses explicit separate flags, and logs confirm actual 30-second fuzz sessions with execution counts.

The comment-removal Fuzz target exposed that deleting a comment can join a slash before the comment with a star after it, forming a new delimiter sequence. Requiring the stripper to be idempotent was incorrect: stylesheet parsing was applying comment removal twice. The stylesheet parser now preprocesses the stylesheet once and sends already-cleaned declaration bodies to `parseCSSDeclarationsWithoutCommentRemoval`; inline styles still receive one preprocessing pass through `parseCSSDeclarations`.

## Validation

- [x] All three bounded Fuzz targets passed in [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316).
- [ ] Full tests/vet for the parser single-pass refactor and regression test: Ubuntu and Windows passed; macOS pending in [Go run 50252602183](https://github.com/jilieryuyi/go-headless/actions/runs/50252602183).

