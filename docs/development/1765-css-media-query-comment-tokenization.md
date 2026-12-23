# Stage 1765 — CSS media-query comment tokenization

## Scope

Lock down CSS comment removal and token-boundary behavior in media queries.

## Coverage

The existing `TestCSSViewportMediaQueryClauseListsAndBooleanComposition` table now covers leading and trailing comments, comments between tokens, comments within feature values, comments adjacent to tokens without whitespace, and unterminated comments. No new test file was created.

The production evaluator behavior is unchanged. Its media-type validation comment was clarified to mention both current standardized types and deprecated aliases.

## Verification

Pending user-local verification:

```powershell
go test . -run '^TestCSSViewportMediaQueryClauseListsAndBooleanComposition$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

All changes are committed directly to `main`. CI results are ignored.
