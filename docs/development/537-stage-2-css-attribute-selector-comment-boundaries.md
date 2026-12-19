# Stage 537 — Comment boundaries in CSS attribute selector flags and values

## Goal
Verify comment removal around attribute-selector operators, quoted values, and case-sensitivity flags preserves CSS token boundaries and matching semantics.

## Scope
- Cover comments between attribute names and operators, and around operator tokens.
- Cover comments adjacent to quoted/unquoted values while preserving literal comment-like text inside strings.
- Cover the optional `i`/`s` flags with comments immediately before the flag and with explicit whitespace around comments.
- Verify comment delimiters do not corrupt the distinct string and identifier tokens.
- Exercise direct selector matching and stylesheet computed-style cascade.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected existing attribute operator, escaped-string, case-flag, and malformed-selector tests.
- [x] Added direct matching cases for comments around attribute names, operators, values, and `i`/`s` flags.
- [x] Confirmed comment-delimited `i`/`s` modifiers remain valid tokens without requiring surrounding whitespace, consistent with the Selectors Level 4 grammar.
- [x] Added stylesheet cascade coverage for case-insensitive, case-sensitive, and unquoted attribute values.
- [x] Verified comment-like text inside a quoted attribute value remains literal.
- [x] Corrected an invalid negative expectation after checking the Selectors Level 4 attribute-selector grammar; no production defect was demonstrated.
- [x] Corrected an invalid negative expectation after checking the Selectors Level 4 grammar; no production defect was demonstrated.
- [x] Corrected test commit Go run [4614](https://github.com/jilieryuyi/go-headless/actions/runs/50444332363) was queued at last check; the earlier run 4610 failed only on the invalid negative expectation.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 538.

## Status
IMPLEMENTED; VALIDATION PENDING.
