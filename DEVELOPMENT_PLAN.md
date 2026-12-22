# Development Plan

This plan tracks incremental implementation and regression coverage for go-headless.
Update the status and progress when a work item is completed; keep tests grouped by module.

## Layout and CSS block flow

| Item | Status | Progress | Notes |
|---|---|---:|---|
| Restore parsing/buildability of the block layout implementation | In progress | 80% | Simplified the last-child margin-collapse predicate in `layout.go`; local `go test ./... -count=1 -v -timeout 10s` still needs to be run. |
| Verify vertical margin-collapse barriers and percentage-height definiteness | In progress | 70% | Preserve existing cases in `layout_test.go`; add regressions in that file when a behavioral defect is reproduced. |
| Continue block sizing and min/max-height edge-case coverage | Planned | 0% | Cover content-box/border-box edges, definite/indefinite percentages, and min/max constraint precedence. |
| Consolidate layout regression coverage | In progress | 60% | Keep related layout tests together in `layout_test.go`; avoid one-file-per-case growth. |

## Validation policy

- Run focused layout tests while iterating, then `go test ./... -count=1 -v -timeout 10s`.
- Treat local Go test output as the validation source; CI status does not block development.
- Do not mark an item complete until its relevant tests have been run successfully.
