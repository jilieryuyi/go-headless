# Stage 1038 — Cancellation during mixed concurrent resource batches

**Status: regression test committed; runtime validation and exact-head CI pending.**

## Finding

fetchResourceBatch waits for every worker and preserves any response already produced. It also marks unfilled result slots with the context error after cancellation. Existing cancellation coverage focused on a context canceled before work started; it did not verify that a completed response survives cancellation of the remaining batch.

## Changes

- [x] Add a buffered completion signal to concurrentScriptTestFetcher for deterministic test coordination.
- [x] Start a five-request concurrent batch, wait until one response has been retained, then cancel the context while other requests are delayed.
- [x] Assert the completed response remains successful and pending result slots report context.Canceled with no response.
- [x] Assert shared budget usage includes only the completed response.
- [x] Assert the batch returns only after all fetch workers exit.
- [x] Reuse page_pipeline_test.go; no new test file.
- [ ] Run focused concurrent batch/fetcher/ResourceBudget tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Test commit: 9b300b6a28bff78d393c564ae858863a556b7f54.
- Production code unchanged: current batch logic already preserves completed responses and marks unfilled slots canceled; this stage adds deterministic regression coverage.

## Next increments

- Review fetchResourceBatch behavior for a fetcher that returns a nil response with a nil error, and define/verify safe handling.
- Recheck Actions; queued jobs are not validation results.
