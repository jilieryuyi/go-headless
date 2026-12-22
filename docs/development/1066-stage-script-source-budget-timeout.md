# Stage 1066 — Isolate required-fetch-wins source-budget regression

**Status: TEST FIX COMMITTED; FOCUSED AND ADJACENT VALIDATION PASSED.**

## Timeout investigation

The reported timeout occurred in a regression intended to verify required/defer fetch completion ahead of slower async siblings while preserving aggregate script-source accounting.

The fixture uses four 4 MiB repeated-character bodies to fill the aggregate budget. It previously passed those large bodies through the real JavaScript executor even though the test does not assert JavaScript behavior. The neighboring inverse-order budget test already uses a no-op executor.

## Changes

- [x] Replace the real JavaScript executor in TestExecuteDocumentScriptsSharesSourceBudgetWhenRequiredFetchWins with a no-op ScriptExecutorFunc.
- [x] Preserve concurrent fetch delays, source payload sizes, aggregate-budget assertions, committed-resource checks, and active-worker cleanup assertion.
- [x] Keep the change in existing page_pipeline_test.go; no new test file.
- [x] Leave production code unchanged.

## Validation

- [x] User ran `go test . -run '^TestExecuteDocumentScriptsSharesSourceBudgetWhenRequiredFetchWins$' -count=1 -v -timeout 30s`; it passed in about 0.11s.
- [x] User ran `go test . -run '^TestExecuteDocumentScripts(RevalidatesBudgetAfterConcurrentAsyncFetch|SharesSourceBudgetWhenRequiredFetchWins)$' -count=1 -v -timeout 30s`; both tests passed, with the pair completing in about 0.23s.
- [x] No goroutine dump was needed because both focused commands completed successfully.
- [ ] Run the full local Go test suite; full-suite status is not established by these focused results.
- [x] CI is intentionally ignored.

## Commit

- `cf28c03bfa3717cb0cdd983b48dd61acdfafd888` — isolate source-budget regression from JavaScript parsing.

The timeout fix is confirmed for the reported and adjacent focused regressions. This does not establish that the full repository test suite passes.
