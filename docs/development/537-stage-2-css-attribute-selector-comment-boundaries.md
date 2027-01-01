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
- [x] Corrected the initial invalid negative expectation after checking Selectors Level 4; no production defect was demonstrated.
- [x] Corrected a stale rule-count assertion found by Go run 4614.
- [x] Stage 537-specific assertions were corrected; later run 4628 failures came from a neighboring namespace fixture that was accidentally edited while adjusting Stage 538 coverage.
- [x] Restored the pre-existing unqualified `href` fixture in commit `b6b74bb`.
- [x] Exact-head Go run [4635](https://github.com/jilieryuyi/go-headless/actions/runs/50444909881): Ubuntu and Windows passed; macOS remained queued.
- [x] Exact-head CSS Fuzz run [770](https://github.com/jilieryuyi/go-headless/actions/runs/50444909800) was still running at last check.
- [ ] Complete macOS and CSS Fuzz validation; continue Stage 540 regardless of queue or failure.

## Status
IMPLEMENTED; VALIDATION PENDING.
