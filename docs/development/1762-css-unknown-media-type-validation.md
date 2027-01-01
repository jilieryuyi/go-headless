# Stage 1762 — Unknown CSS media type validation

## Scope

Ensure invalid media types remain invalid even when a query uses the `not` modifier.

## Changes

The viewport media evaluator now accepts the standardized media types `all`, `screen`, and `print`. Any other media type is rejected before query-level negation is applied. This prevents invalid input such as `not bogus` from evaluating to true.

The existing `TestStylesheetMediaAppliesForViewport` table now covers `all`, `print`, `not print`, `not all`, unknown types, negated unknown types, and `only` with an unknown type. No new test file was created.

## Verification

Pending user-local verification:

```powershell
go test . -run '^TestStylesheetMediaAppliesForViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

All changes are committed directly to `main`. CI results are ignored.
