# Development Plan

This plan tracks incremental implementation and regression coverage for go-headless.
Update the status and progress when a work item is completed; keep tests grouped by module.

## Layout and CSS block flow

| Item | Status | Progress | Notes |
|---|---|---:|---|
| Restore parsing/buildability of the block layout implementation | Awaiting validation | 90% | Prior syntax fix is committed; local `go test ./... -count=1 -v -timeout 10s` still needs to be run. |
| Verify vertical margin-collapse barriers and percentage-height definiteness | In progress | 94% | Bottom-edge collapse checks actual max-height clamping; corrected the initial/explicit `min-height:auto` case so its zero used minimum does not block collapse. Added a grouped regression. |
| Continue block sizing and min/max-height edge-case coverage | In progress | 34% | Margin-collapse checks now ignore invalid negative min/max values consistently with block sizing. Length and percentage parsers reject NaN and infinities; grouped parser regressions cover non-finite tokens. Existing clamp and min-over-max precedence coverage remains in `layout_test.go`. |
| Consolidate layout regression coverage | In progress | 70% | Added grouped negative min/max-height margin-collapse regressions and non-finite length/percentage parser cases in the existing `layout_test.go`; corrected the next-sibling Y expectation to include the 20px collapsed top margin, 10px content height, and 30px collapsed bottom margin (60px total). No new test file; local execution remains pending. |

## Script execution and Runtime scheduling

| Item | Status | Progress | Notes |
|---|---|---:|---|
| Prevent async-script completion handoff stalls | In progress | 98% | Coordinator distinguishes fetch-worker completion from accepted Runtime-owner handoff completion; parent cancellation releases it promptly without dropping queued results. Added a grouped partial-handoff/queue-saturation regression proving a later rejected enqueue cannot strand the coordinator while an earlier completion remains queued. Local focused and full validation remain pending. |

## Validation policy

- Run focused layout tests while iterating, then `go test ./... -count=1 -v -timeout 10s`.
- Treat local Go test output as the validation source; CI status does not block development.
- Do not mark an item complete until its relevant tests have been run successfully.
