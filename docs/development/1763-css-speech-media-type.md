# Stage 1763 — CSS speech media type support

## Scope

Recognize the deprecated but standardized `speech` media type without treating it as a screen output.

## Changes

The media-type validator now accepts `speech` alongside `all`, `screen`, and `print`. The existing evaluator's output matching remains screen-oriented: `speech` does not match, `not speech` does, and `only speech` does not.

Regression cases were added to `TestStylesheetMediaAppliesForViewport` in `page_pipeline_test.go`; no new test file was created.

## Verification

Pending user-local verification:

```powershell
go test . -run '^TestStylesheetMediaAppliesForViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

All changes are committed directly to `main`. CI results are ignored.
