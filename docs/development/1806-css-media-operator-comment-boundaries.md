# Stage 1806 — Comment-adjacent media operator boundaries

## Goal

Make top-level Media Queries `and` / `or` token boundary detection consistent when CSS comments are removed before tokenization.

## Findings

The shared media-query scanner already accepted a closing parenthesis immediately before an operator. Its right-boundary helper, however, accepted only whitespace or end-of-input after the operator. This rejected a valid following parenthesized operand when a comment separated the operator from its opening parenthesis, despite comments being removed before tokenization.

## Implementation

- Treat an opening parenthesis as a valid right token boundary after top-level `and` / `or`.
- Continue requiring actual whitespace or a parenthesis token boundary; comments alone do not turn an adjacent identifier into an operator.
- Add conjunction and disjunction regressions with comments on both sides and no whitespace around the comment boundaries.
- Keep tests in the existing `page_pipeline_test.go`; no new test file.

## Progress

- [x] Record Stage 1805 full-suite pass reported by the user.
- [x] Fix parenthesis right-boundary detection after media operators.
- [x] Cover comment-adjacent `and` and `or`.
- [x] Cover non-operator identifier adjacency.
- [x] User reported `go test ./... -count=1 -v -timeout 300s` passed after this stage.
- [x] Commit directly to `main`; CI ignored.

## Verification

User-reported validation: `go test ./... -count=1 -v -timeout 300s` — all tests passed (2026-12-23).

```powershell
go test . -run '^TestCSSViewportNestedMediaConditionOperatorPrecedence$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
