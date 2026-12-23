# Stage 1807 — Escaped parentheses in the media-query scanner

## Goal

Strengthen regression coverage for CSS escapes that resemble structural parentheses, ensuring the shared media-query scanner does not alter nesting depth when a parenthesis is escaped.

## Implementation

- Add direct scanner coverage for an escaped closing parenthesis at top level.
- Add direct scanner coverage for an escaped closing parenthesis inside a parenthesized group.
- Verify the following top-level `and` remains detectable and the escaped delimiter does not cause false unmatched-parenthesis errors.
- Keep tests in the existing `page_pipeline_test.go`; no new test file.
- No production change was necessary: the scanner already consumes CSS escapes before processing structural delimiters.

## Progress

- [x] Record Stage 1806 full-suite pass reported by the user.
- [x] Cover escaped closing parenthesis at top level.
- [x] Cover escaped closing parenthesis inside a nested group.
- [ ] Verify Stage 1807 with focused and full local tests.
- [x] Commit directly to `main`; CI ignored.

## Verification

The user-reported Stage 1806 full-suite pass predates these new regression cases and is not counted as Stage 1807 validation.

```powershell
go test . -run '^TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
