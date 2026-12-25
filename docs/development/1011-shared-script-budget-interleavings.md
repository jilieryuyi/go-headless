# Stage 1011 — Shared async/required script source-budget interleavings

**Status: REGRESSION COMMITTED; VALIDATION PENDING**

## Scope

Exercise both legal completion orders when external async scripts and a required defer/parser-blocking script share the navigation-wide script source budget. The existing async-first regression covers async resources consuming the budget before the required fetch is committed. This stage adds the inverse ordering, where a fast required resource reserves bytes first and slower async siblings contend for the remainder.

## Completed

- [x] Add `TestExecuteDocumentScriptsSharesSourceBudgetWhenRequiredFetchWins` to the existing `page_pipeline_test.go`.
- [x] Assert the defer resource is committed before slower async siblings complete.
- [x] Assert aggregate resource-budget exhaustion is fatal, committed script bytes stay within `maxTotalScriptBytes`, and workers are joined before return.
- [x] Keep tests consolidated; no new test file.

## Pending

- [ ] Run the focused test repeatedly to check timing stability.
- [ ] Run `CGO_ENABLED=0 go test ./...`.
- [ ] Run race tests and `go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; fix failures without stopping subsequent development.
- [x] Extend the existing deferred-fetch pump regression to verify Promise microtasks queued by an async script are drained before the next defer script executes.
- [x] Audit async/required completion and cancellation boundaries against existing colocated tests: async-first/defer-first budget exhaustion, pumping during parser-blocking/defer waits, Promise microtask checkpoints, overlapping fetch cancellation, and cancellation after an async host completion is queued. No additional production change was justified by this review.

## Change record

- Test commit: `a110e076e9cc35c7cbbb4e0e76a50dc88da96e4c`.
- Exact-head Actions run: `50782330205` (queued at the last check; no pass is claimed).


Additional test commit: `81406be40a65fd21d6cb7f022f2da14003cf6081`.
