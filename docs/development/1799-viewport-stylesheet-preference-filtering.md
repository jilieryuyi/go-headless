# Stage 1799 — Viewport stylesheet preference filtering

## Goal

Verify that resource discovery applies discrete user-preference media features consistently before issuing stylesheet requests.

## Implementation

- Extended the existing `TestDiscoverResourcesForViewport` fixture in `page_pipeline_test.go`.
- Covered the deterministic `prefers-reduced-data: no-preference` and `prefers-contrast: no-preference` baselines.
- Covered the non-matching `prefers-reduced-data: reduce` value and query-level negation of that valid feature.
- Kept the test in the existing page-pipeline test file; no new test file was created.

## Progress

- [x] Add stylesheet-discovery regression coverage.
- [x] Assert matching resource order and exclusion of non-matching media.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

PowerShell:

```powershell
go test . -run '^TestDiscoverResourcesForViewport$' -count=50 -v
go test ./... -count=1 -v -timeout 300s
```

