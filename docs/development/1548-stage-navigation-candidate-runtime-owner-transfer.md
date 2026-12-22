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
- [x] Add `TestNavigationCandidateCloseReleasesUncommittedRuntimeOwner` in existing `page_test.go`.
- [x] Add `TestNavigationCandidateClosePreservesCommittedRuntimeOwner` in existing `page_test.go`.
- [x] Ignore CI results completely.

## Validation

The full local test suite passed according to the user's report. The two direct owner-transfer regressions were added in commit `99bbbe791f9aa26847d2c9e3f83b48e257916a12`, but have not yet been run locally.

## Implementation status

Source audit only; no production code change was justified.


## Follow-up — Stage 1549 test coverage

The ownership contract is now covered in both directions:
- failed/uncommitted candidate cleanup closes the owner and is idempotent;
- committed candidate cleanup preserves a usable owner.

Both tests are in `page_test.go`. No production-only hooks or new test files were introduced. Local validation is pending.


## Stage 1549 validation update

The user reported that `go test ./... -count=1 -v -timeout 300s` passed after the two Stage 1549 regression tests were committed. The command was not repeated. Stage 1549's two new tests are therefore included in the reported passing full-suite run.
