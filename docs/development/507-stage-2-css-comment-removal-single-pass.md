# Stage 507 — Preserve single-pass CSS comment removal across stylesheet parsing

## Goal

Prevent CSS comments that are removed once from being reinterpreted as new comment openers by later stylesheet scanners. A comment removal can join adjacent delimiters (for example, `//**/*` becoming `/*`); the joined bytes are component-value data and must not be scanned as a second comment.

## Planned changes

- Scan raw stylesheet structure before comment removal so braces and semicolons inside original comments are ignored.
- Strip comments once from extracted at-rule statements, selector headers, and declaration bodies; retain comment-aware boundary recovery without running another removal pass.
- Parse already-stripped declaration bodies without comment-aware rescanning in the declaration splitter or colon finder.
- Keep tests in root `css_test.go`, beside `css.go`.
- Record exact-head Go/CSS Fuzz outcomes. CI failures do not block Stage 508.

## Progress

- [x] Reviewed Go CI [50438696144](https://github.com/jilieryuyi/go-headless/actions/runs/50438696144): only the two single-pass stylesheet comment-removal regressions remain in this area.
- [x] Changed `parseCSS` to scan raw source and strip comments only after extracting statements, headers, and declaration bodies.
- [x] Added raw-comment skipping to block-start and at-rule statement scanners.
- [x] Kept declaration boundary scanning comment-aware so a newly joined unterminated opener remains opaque through the declaration terminator and preserves the expected `/*;` custom-property token stream.
- [ ] Verify the single-pass comment-removal regressions in exact-head Go CI and record CSS Fuzz.

## Status

IMPLEMENTED; CI VALIDATION PENDING.
