# Development Plan

This plan tracks incremental implementation and regression coverage for go-headless.
Update the status and progress when a work item is completed; keep tests grouped by module.

## Layout and CSS block flow

| Item | Status | Progress | Notes |
|---|---|---:|---|
| Restore parsing/buildability of the block layout implementation | Awaiting validation | 90% | Prior syntax fix is committed; local `go test ./... -count=1 -v -timeout 10s` still needs to be run. |
| Verify vertical margin-collapse barriers and percentage-height definiteness | In progress | 92% | Bottom-edge collapse now checks whether resolved `max-height` actually clamps natural content; unresolved percentage values behave as none. Top-edge behavior remains separately covered. |
| Continue block sizing and min/max-height edge-case coverage | In progress | 30% | Added a pre-collapse clamp check for absolute and definite-percentage `max-height`, accounting for border-box inner edges; further min/max precedence cases remain. |
| Consolidate layout regression coverage | In progress | 65% | Added first-child `max-height` barrier cases to the existing `layout_test.go`; no new test file. |

## Validation policy

- Run focused layout tests while iterating, then `go test ./... -count=1 -v -timeout 10s`.
- Treat local Go test output as the validation source; CI status does not block development.
- Do not mark an item complete until its relevant tests have been run successfully.
