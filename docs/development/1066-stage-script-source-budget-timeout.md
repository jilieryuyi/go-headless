# Stage 1066 — Isolate required-fetch-wins source-budget regression

**Status: TEST FIX AND DOCUMENTATION COMMITTED; VALIDATION PENDING.**

## Timeout investigation

The reported timeout occurred in a regression intended to verify required/defer fetch completion ahead of slower async siblings while preserving aggregate script-source accounting.

The fixture uses four 4 MiB repeated-character bodies to fill the aggregate budget. It previously passed those large bodies through the real JavaScript executor even though the test does not assert JavaScript behavior. The neighboring inverse-order budget test already uses a no-op executor.

## Changes

- [x] Replace the real JavaScript executor in TestExecuteDocumentScriptsSharesSourceBudgetWhenRequiredFetchWins with a no-op ScriptExecutorFunc.
- [x] Preserve concurrent fetch delays, source payload sizes, aggregate-budget assertions, committed-resource checks, and active-worker cleanup assertion.
- [x] Keep the change in existing page_pipeline_test.go; no new test file.
- [x] Leave production code unchanged.

## Validation

- [ ] Run `go test . -run '^TestExecuteDocumentScriptsSharesSourceBudgetWhenRequiredFetchWins$' -count=1 -v -timeout 30s`.
- [ ] If the focused test still times out, capture the complete goroutine dump; the initial user report was truncated before the blocked test goroutine stack.
- [ ] Run the adjacent inverse-order budget regression after the focused test.
- [ ] CI is intentionally ignored.

## Commit

- `cf28c03bfa3717cb0cdd983b48dd61acdfafd888` — isolate source-budget regression from JavaScript parsing.

This is a test-scope correction based on source inspection, not a confirmed test pass or proof that all possible timeout causes are eliminated.
