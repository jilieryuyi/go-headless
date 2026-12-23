# Stage 1808 — Required whitespace after media operators

## Problem

The user reported three failing cases in `TestCSSViewportMediaCommentsAroundModifiersAndOperators`:

- `and(` was accepted without required whitespace.
- `and/* comment */(` was accepted even though comments do not create whitespace.
- `or(` was accepted without required whitespace.

The failures came from Stage 1806's change that treated an opening parenthesis as a valid right-hand token boundary for `and` / `or`.

## Fix

- Restore the grammar requirement that an actual CSS whitespace character follows `and` or `or`.
- Continue skipping comments while checking the next meaningful byte, but do not treat a comment or following parenthesis as whitespace.
- Preserve the existing left-boundary behavior for a closing parenthesis immediately preceding an operator.
- Update the Stage 1806 regression cases so comments adjacent to the operator and opening parenthesis are rejected, matching the existing media-query grammar tests.
- Keep all tests in `page_pipeline_test.go`.

## Progress

- [x] Reproduce the three reported failure conditions from the test expectations.
- [x] Fix the shared operator right-boundary helper.
- [x] Follow-up Stage 1810: reject malformed operator-plus-parenthesis boundaries so they cannot fall through to permissive media-type parsing.
- [x] Align regression expectations with the required-whitespace rule.
- [x] Verify focused and full local tests: the user reported `go test ./... -count=1 -v -timeout 300s` passed after the follow-up fixes.n`; CI ignored.

## Verification

**User validation:** `go test ./... -count=1 -v -timeout 300s` — passed (reported 2026-12-23). No CI results were inspected or used.

The user subsequently reported `go test ./... -count=1 -v -timeout 300s` passed after the malformed-boundary correction.

```powershell
go test . -run '^(TestCSSViewportMediaCommentsAroundModifiersAndOperators|TestCSSViewportNestedMediaConditionOperatorPrecedence|TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries)$' -count=20 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
