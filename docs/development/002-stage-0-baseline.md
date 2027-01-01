# Stage 0 — Baseline Recorded

## Changes made

- Added `docs/development/000-development-plan.md` with the staged plan and engineering workflow.
- Added `docs/development/001-project-audit.md` documenting the verified source tree, current feature boundaries, and concrete observations.
- Linked both records from `docs/roadmap.md`.
- Corrected the stale `Document.Layout` comment in `layout.go`: adjacent in-flow block-sibling vertical margins are implemented; parent/child and empty-block margin collapsing remain unsupported.

## Scope and rationale

This was a documentation and contract-accuracy increment only. No runtime behavior was intentionally changed. No new test was necessary for the comment-only source correction; the existing layout tests already exercise adjacent sibling margin collapse.

## Verification

- Confirmed the changes are on `main`.
- GitHub Actions workflow `Go` was automatically queued for commit `bebc85fb1bf30f9e39f6bf9d074a202608c7e3aa` at the time of this record. Result was not yet available when checked.
- No local Go test or vet execution is claimed.

## Next step

Begin the first code-bearing increment only after selecting a narrowly scoped behavior gap with an explicit regression test. Priority candidates are DOM API/mutation semantics or CSS parser error recovery; avoid attempting a full standards implementation in one change.
