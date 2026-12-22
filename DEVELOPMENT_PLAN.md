# Development Plan

This plan tracks incremental implementation and regression coverage for go-headless.
Update the status and progress when a work item is completed; keep tests grouped by module.

## Layout and CSS block flow

| Item | Status | Progress | Notes |
|---|---|---:|---|
| Restore parsing/buildability of the block layout implementation | Awaiting validation | 90% | Prior syntax fix is committed; local `go test ./... -count=1 -v -timeout 10s` still needs to be run. |
| Verify vertical margin-collapse barriers and percentage-height definiteness | In progress | 85% | Corrected the rule: any specified absolute `max-height` is a margin-collapse barrier, even if it does not clamp; unresolved percentage values act as `none`. |
| Continue block sizing and min/max-height edge-case coverage | In progress | 25% | `max-height` margin-collapse handling now follows the specified-value barrier rule; broader box-sizing and percentage cases remain. |
| Consolidate layout regression coverage | In progress | 60% | Keep related layout tests together in `layout_test.go`; avoid one-file-per-case growth. |

## Validation policy

- Run focused layout tests while iterating, then `go test ./... -count=1 -v -timeout 10s`.
- Treat local Go test output as the validation source; CI status does not block development.
- Do not mark an item complete until its relevant tests have been run successfully.
