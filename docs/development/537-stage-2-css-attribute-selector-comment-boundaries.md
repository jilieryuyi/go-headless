# Stage 537 — Comment boundaries in CSS attribute selector flags and values

## Goal
Verify comment removal around attribute-selector operators, quoted values, and case-sensitivity flags preserves CSS token boundaries and matching semantics.

## Scope
- Cover comments between attribute names and operators, and around operator tokens.
- Cover comments adjacent to quoted/unquoted values while preserving literal comment-like text inside strings.
- Cover the optional `i`/`s` flags with explicit whitespace on either side of comments.
- Verify comments do not synthesize the whitespace required before a flag.
- Exercise direct selector matching and stylesheet computed-style cascade.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected existing attribute operator, escaped-string, case-flag, and malformed-selector tests.
- [ ] Add comment-aware attribute selector regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 538.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
