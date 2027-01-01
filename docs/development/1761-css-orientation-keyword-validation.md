# Stage 1761 — CSS orientation keyword validation

## Scope

Add targeted regression coverage for orientation media-feature keyword handling.

## Changes

Extended the existing `TestStylesheetMediaAppliesForViewport` table in `page_pipeline_test.go` to cover:

- ASCII case-insensitivity for the feature name and values.
- Rejection of unsupported values such as `diagonal`.
- Fail-closed behavior when invalid orientation values are negated.
- Fail-closed behavior when viewport dimensions needed for orientation are unavailable, including under negation.

No production-code change was required: the current evaluator lowercases the feature expression and accepts only `landscape` and `portrait`. No new test file was added.

## Verification

The user reported the full suite passed after Stage 1760. This stage still requires fresh local verification:

```powershell
go test . -run '^TestStylesheetMediaAppliesForViewport$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

All changes are committed directly to `main`. CI results are ignored.
