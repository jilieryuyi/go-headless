# Stage 1764 — Legacy CSS media type aliases

## Scope

Recognize deprecated CSS media types as valid syntax while retaining the screen-oriented renderer's matching behavior.

## Changes

The media-type validator now recognizes `aural`, `braille`, `embossed`, `handheld`, `projection`, `tty`, and `tv`, in addition to the modern types. These legacy types do not match the screen renderer, but query-level negation can match them.

Regression coverage was added to the existing `TestCSSViewportMediaQueryClauseListsAndBooleanComposition` table in `page_test.go`; no new test file was created.

## Verification

Pending user-local verification:

```powershell
go test . -run '^TestCSSViewportMediaQueryClauseListsAndBooleanComposition$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

All changes are committed directly to `main`. CI results are ignored.
