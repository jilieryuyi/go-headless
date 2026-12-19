# Stage 542 — Escaped @namespace at-rule and URL-function comment boundaries

## Goal
Verify comment removal preserves CSS tokenization when an escaped `@namespace` at-rule keyword or escaped/unescaped `url()` function identifier is adjacent to a comment.

## Scope
- Cover a hexadecimal escape in the `@namespace` keyword with its required whitespace terminator before a comment.
- Cover comments between the `url` function identifier and its opening parenthesis.
- Cover an escaped `url` function identifier followed by a comment.
- Verify namespace-qualified selectors bind to the decoded URI after parsing.
- Keep all CSS regressions in root `css_test.go`; modify production code only if a failing regression demonstrates a defect.

## Progress
- [x] Added escaped at-rule keyword coverage.
- [x] Added comment-separated `url()` function-name coverage.
- [x] Added escaped URL function identifier coverage.
- [x] Kept tests beside the CSS implementation in root `css_test.go`.
- [x] Exact-head Go run [4698](https://github.com/jilieryuyi/go-headless/actions/runs/50445825867) was queued at last check after the Stage 541 fixture correction.
- [x] Exact-head CSS Fuzz run [782](https://github.com/jilieryuyi/go-headless/actions/runs/50445825889) was queued at last check.
- [ ] Complete cross-platform and Fuzz validation; failures or queue delays do not block Stage 543.

## Acceptance
- Each valid stylesheet produces exactly one CSS rule.
- Each rule's namespace-qualified selector matches an element with the expected namespace URI.
- No whitespace is synthesized or removed beyond CSS comment and escape-token semantics.

- [x] Exact-head Go run [4733](https://github.com/jilieryuyi/go-headless/actions/runs/50446206126) was queued on Ubuntu, Windows, and macOS at last check.
- [x] Exact-head CSS Fuzz run [786](https://github.com/jilieryuyi/go-headless/actions/runs/50446206154) was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block the next stage.

## Status
IMPLEMENTED; VALIDATION PENDING.


## Latest exact-head CI
- Go run [4775](https://github.com/jilieryuyi/go-headless/actions/runs/50446746999): Ubuntu and Windows were running; macOS was queued at last check.
- CSS Fuzz run [795](https://github.com/jilieryuyi/go-headless/actions/runs/50446747010) was running at last check.
- Continue subsequent stages regardless of queue or failure.
