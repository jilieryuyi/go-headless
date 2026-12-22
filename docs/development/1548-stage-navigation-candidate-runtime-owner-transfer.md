# Stage 1548 — Page navigation candidate Runtime-owner transfer audit

## Scope

Verify the ownership contract for the JavaScript Runtime created while a navigation candidate is parsed and its scripts execute.

## Findings

- `Navigate` installs deferred candidate cleanup immediately after constructing the candidate.
- `navigationCandidate.close` cancels the candidate context and closes its Runtime owner unless the candidate has reached `NavigationPhaseCommitted`.
- During commit, the candidate owner is published to `Page.jsOwner` together with the new document and generation.
- The previous active owner is closed only after the replacement state has been published and the Page locks have been released.
- Therefore failed/superseded candidates should release their private Runtime, while committed candidates transfer ownership to the Page.
- Existing tests cover adjacent behavior (failed navigation, superseding navigation, and Page.Close), but do not directly assert both owner-transfer outcomes.

## Checklist

- [x] Record user-reported full local test success: `go test ./... -count=1 -v -timeout 300s`.
- [x] Trace candidate owner creation and deferred cleanup.
- [x] Trace ownership transfer at commit and retirement of the previous owner.
- [x] Reuse the existing Page test module.
- [ ] Add a regression proving failed candidates close their Runtime owner.
- [ ] Add a regression proving committed candidates retain a usable Runtime owner after candidate cleanup.
- [x] Ignore CI results completely.

## Validation

The full local test suite passed according to the user's report. No tests were rerun during this audit. The two direct owner-transfer regressions remain pending.

## Implementation status

Source audit only; no production code change was justified.
