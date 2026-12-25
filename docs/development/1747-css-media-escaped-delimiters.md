# Stage 1747 — Escaped delimiters in CSS media scanning

## Scope

Expand direct regression coverage for CSS escapes in the shared media-query lexical scanner.

## Cases added

- An escaped comma remains part of a token and does not split a media list.
- An escaped opening parenthesis does not increment scanner nesting depth.
- A hexadecimal escape followed by its optional terminating whitespace does not create a false `and` separator; the subsequent actual top-level conjunction is still recognized.

All cases are added to the existing `TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries` table in `page_pipeline_test.go`. No new test file and no production change.

## Status

Committed directly to `main`; local verification pending. CI ignored.

## Validation

```powershell
go test . -run '^TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
