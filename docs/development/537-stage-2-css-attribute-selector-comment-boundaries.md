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
- [x] Added direct matching cases for comments around attribute names, operators, values, and `i`/`s` flags.
- [x] Added negative coverage proving comments do not synthesize the whitespace required before a case flag.
- [x] Added stylesheet cascade coverage for case-insensitive, case-sensitive, and unquoted attribute values.
- [x] Verified comment-like text inside a quoted attribute value remains literal.
- [x] Corrected an invalid negative expectation after checking the Selectors Level 4 attribute-selector grammar; no production defect was demonstrated.
- [ ] Run focused/full Go tests and vet on the corrected test commit.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 538.

## Status
IMPLEMENTED; VALIDATION PENDING.
