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
- [ ] Add comment/escape interaction regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 542.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
