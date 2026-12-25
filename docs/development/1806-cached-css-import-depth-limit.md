# Stage 1806 — Cached CSS imports still obey nesting limits

## Goal

Ensure the navigation-scoped CSS import expansion cache cannot bypass the configured maximum nesting depth.

## Finding and implementation

The import expansion path previously checked the cache before checking whether the current `@import` edge exceeded the nesting limit. A stylesheet already expanded in another branch could therefore be reused at a depth where an uncached import would have been rejected.

Moved the depth guard ahead of the cache lookup. Applicable imports now obey the same nesting limit regardless of whether their expanded content is cached. Cache hits still avoid duplicate downloads and parsing when within the permitted depth.

## Coverage

Added a subtest to the existing `TestNavigateCSSImportFailuresAndLimits` in `page_pipeline_test.go`:
- First import a shared stylesheet to populate the cache.
- Follow a separate, deeply nested branch that imports the same shared URL beyond the allowed depth.
- Assert navigation fails with the nesting-limit error.
- Assert the shared stylesheet was fetched only once and the branch requests stop at the expected boundary.

No new test file.

## Progress

- [x] Enforce the nesting limit before cache lookup.
- [x] Cover a cached stylesheet imported beyond the maximum nesting depth.
- [x] Assert cache reuse and request counts.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

```powershell
go test . -run '^TestNavigateCSSImportFailuresAndLimits/cached_import_does_not_bypass_nesting_limit$' -count=20 -v -timeout 300s
go test ./... -count=1 -v -timeout 300s
```
