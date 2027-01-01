# Stage 1748 — Logical whitespace across CSS escapes

## Report / root cause

The shared media scanner correctly consumes CSS escapes before processing delimiters, but the `and` boundary check inspected the preceding raw source byte. A newline consumed by a backslash-newline escape, or whitespace consumed as the terminator of a hexadecimal escape, could therefore be mistaken for actual token-separating whitespace.

## Fix

- Track `previousWhitespace` as scanner state.
- Clear it after CSS escapes, comments, and quoted-string boundaries.
- Set it only when an unescaped CSS whitespace character is consumed.
- Use this logical state when deciding whether `and` starts at a token boundary.

## Regression coverage

Added two cases to the existing `TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries` table:
- A hexadecimal escape whose terminating space must not create an `and` boundary.
- An escaped newline before `and` must not create a boundary.

No new test file.

## Status

Committed directly to `main`; local verification pending. CI ignored.

## Validation

```powershell
go test . -run '^TestSplitCSSMediaTopLevelRespectsCSSLexicalBoundaries$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
