# Stage 541 — Comments adjacent to escaped @namespace prefix and URL tokens

## Goal
Verify comments adjacent to CSS escapes in @namespace prefixes and unquoted URL tokens preserve escape consumption and namespace binding.

## Scope
- Cover comments between hexadecimal escapes and following identifier characters in namespace prefixes.
- Verify actual whitespace escape terminators remain distinct from comments.
- Cover comments adjacent to escaped hexadecimal URL-token characters.
- Exercise parseCSSNamespaceAtRule and subsequent qualified selector matching.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected existing escaped namespace-prefix and escaped URL-token tests.
- [x] Added escaped-prefix cases where comments are removed inside a single identifier token.
- [x] Corrected the fixture to reflect CSS escape semantics: the single whitespace terminates the hexadecimal escape and is consumed; the following `g` continues the same identifier token.
- [x] Added URL-token cases for hexadecimal space and parenthesis escapes adjacent to comments.
- [x] Corrected the initial test expectation: whitespace consumed as a hexadecimal escape terminator does not end the namespace identifier.
- [x] Exact-head Go run [4698](https://github.com/jilieryuyi/go-headless/actions/runs/50445825867) was queued at last check on all three platforms after correcting the escape-terminator fixture.
- [x] Exact-head CSS Fuzz run [782](https://github.com/jilieryuyi/go-headless/actions/runs/50445825889) was queued at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block Stage 542.

- [x] Exact-head Go run [4733](https://github.com/jilieryuyi/go-headless/actions/runs/50446206126) was queued on Ubuntu, Windows, and macOS at last check.
- [x] Exact-head CSS Fuzz run [786](https://github.com/jilieryuyi/go-headless/actions/runs/50446206154) was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block the next stage.

## Status
IMPLEMENTED; VALIDATION PENDING.


## Latest exact-head CI
- Go run [4775](https://github.com/jilieryuyi/go-headless/actions/runs/50446746999): Ubuntu and Windows were running; macOS was queued at last check.
- CSS Fuzz run [795](https://github.com/jilieryuyi/go-headless/actions/runs/50446747010) was running at last check.
- Continue subsequent stages regardless of queue or failure.
