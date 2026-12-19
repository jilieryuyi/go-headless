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
- [x] Exact-head Go run [4675](https://github.com/jilieryuyi/go-headless/actions/runs/50445621236) failed only on the earlier double-whitespace fixture expectation on Ubuntu and Windows; macOS remained queued.
- [ ] Validate corrected single-terminator fixture on the latest commit; workflow lookup is pending.
- [ ] Complete CSS Fuzz validation; failures/queue delays do not block Stage 542.

## Status
IMPLEMENTED; VALIDATION PENDING.
