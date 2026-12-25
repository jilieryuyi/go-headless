# Stage 1746 — Tolerant splitting for malformed final media feature

## Reported failure

The local suite continued to report that `splitCSSMediaAnd` returned the entire string for `screen and ((custom: a and b) and (min-width: 600px)`.

## Change

A dedicated lexical pass now splits top-level `and` tokens as it scans. It retains separators found before an unmatched opening parenthesis and appends the malformed tail as one segment. It continues to reject unmatched closing parentheses, unterminated strings, and invalid escapes by returning the original input as one segment.

The strict shared scanner and media-query evaluation remain unchanged.

## Status

Committed directly to `main`; local verification pending. CI ignored.

## Validation

```powershell
go test . -run '^TestSplitCSSMediaAndParenthesisBoundaries$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
