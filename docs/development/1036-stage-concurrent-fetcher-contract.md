# Stage 1036 — Concurrent Fetcher cancellation and limit contract

**Status: test-helper hardening committed; runtime validation and exact-head CI pending.**

## Finding

The concurrentScriptTestFetcher test double waits on either a release signal or context cancellation. If both become ready together, select may choose release; without a second context check, the helper could continue and return a response after cancellation. It also returned a generic error for per-response overflow instead of the ResourceFetcher budget sentinel.

## Changes

- [x] Recheck context cancellation after the wait/release point and before response construction or budget reservation.
- [x] Reject non-positive and exceeded per-response limits with errResourceBudgetExceeded.
- [x] Keep aggregate budget rejection distinguishable with the same sentinel.
- [x] Add tests for already-canceled context with release ready, per-response overflow, and aggregate-budget overflow.
- [x] Reuse page_pipeline_test.go; no new test file.
- [ ] Run focused concurrent fetcher, batch, HTTP loader, and ResourceBudget tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Test/helper commit: 1005739496dfd615d8d0b1ad2d4eaac01f4e6594.
- Production code unchanged; this closes a test-double cancellation race and aligns its error contract with ResourceFetcher.

## Next increments

- Audit fetchResourceBatch behavior when individual concurrent requests fail or context is canceled while other requests complete.
- Recheck Actions runs; queued jobs are not validation results.
