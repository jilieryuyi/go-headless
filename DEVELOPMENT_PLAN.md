# Development Plan

This plan tracks incremental implementation and regression coverage for go-headless.
Update the status and progress when a work item is completed; keep tests grouped by module.

## Layout and CSS block flow

| Item | Status | Progress | Notes |
|---|---|---:|---|
| Restore parsing/buildability of the block layout implementation | Awaiting validation | 90% | Prior syntax fix is committed; local `go test ./... -count=1 -v -timeout 10s` still needs to be run. |
| Verify vertical margin-collapse barriers and percentage-height definiteness | In progress | 94% | Bottom-edge collapse checks actual max-height clamping; corrected the initial/explicit `min-height:auto` case so its zero used minimum does not block collapse. Added a grouped regression. |
| Continue block sizing and min/max-height edge-case coverage | In progress | 30% | Added a pre-collapse clamp check for absolute and definite-percentage `max-height`, accounting for border-box inner edges; further min/max precedence cases remain. |
| Consolidate layout regression coverage | In progress | 68% | Added explicit `min-height:auto` plus non-clamping `max-height` coverage to the existing `layout_test.go`; no new test file. |

## Script execution and Runtime scheduling

| Item | Status | Progress | Notes |
|---|---|---:|---|
| Prevent async-script completion handoff stalls | In progress | 95% | Moved terminal delivery into Runtime-owner completion lifecycle with an explicit discard callback; shutdown drains queued completions into terminal results, while the fetch coordinator no longer waits for owner application and can report parent cancellation promptly. Focused regression tests still need execution. |

## Validation policy

- Run focused layout tests while iterating, then `go test ./... -count=1 -v -timeout 10s`.
- Treat local Go test output as the validation source; CI status does not block development.
- Do not mark an item complete until its relevant tests have been run successfully.
