# Stage 1037 — Partial concurrent resource-batch failures

**Status: regression test committed; runtime validation and exact-head CI pending.**

## Finding

fetchResourceBatch preserves request order by writing each worker result into its original index and waits for all workers before returning. Existing coverage verified bounded concurrency and order for successful requests, but did not explicitly verify mixed success/failure outcomes under out-of-order completion.

## Changes

- [x] Add a mixed-outcome batch test with a delayed success, a request-specific failure, and a faster success.
- [x] Assert response/error slots remain aligned with original request order.
- [x] Assert the failed request does not return a response or consume shared budget.
- [x] Assert successful response bodies are accounted and workers are drained before return.
- [x] Reuse page_pipeline_test.go; no new test file.
- [ ] Run focused batch/fetcher/ResourceBudget tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Test commit: f6442a87b286c0472f1de18915922443b8a3bd8f.
- No production change was made: the implementation's indexed result slots and worker wait already provide the expected behavior; this stage adds explicit regression coverage.

## Next increments

- Review cancellation during mixed concurrent batches, including already-completed successes and requests that never start.
- Recheck Actions status; queued jobs are not validation results.
