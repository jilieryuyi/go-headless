# Stage 1745 — Preserve conjunction splits before malformed trailing groups

## Reported failure

`TestSplitCSSMediaAndParenthesisBoundaries/unclosed_parenthesis_shields_following_and` expected the valid top-level `and` before the malformed tail to remain split.

## Root cause

The shared scanner discarded all previously collected segments when it reached end-of-input with an unmatched opening parenthesis. `splitCSSMediaAnd` then fell back to returning the entire raw string.

## Fix

- Preserve already recognized top-level conjunctions when only the final group has unmatched opening parentheses.
- Keep the malformed tail as one opaque final segment.
- Return `balanced=false` so media-query evaluation still rejects malformed syntax.
- Reuse the existing test in `page_test.go`; no new test file.

## Status

Implementation and plan/roadmap updates committed directly to `main`. Local verification pending. CI ignored as requested.

## Validation

```powershell
go test . -run '^TestSplitCSSMediaAndParenthesisBoundaries$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
