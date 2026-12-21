# Stage 1035 — Script fetcher test-double contract compliance

**Status: test-helper hardening committed; runtime validation and exact-head CI pending.**

## Finding

The recordingScriptFetcher test double reserved response bytes, but did not check its context or enforce the per-response maxBytes argument. That made it weaker than the documented ResourceFetcher contract and could allow tests using this helper to mask a cancellation or size-limit regression.

## Changes

- [x] Make recordingScriptFetcher return a context error before producing a response or reserving bytes.
- [x] Enforce maxBytes before reserving and returning the test response.
- [x] Use errResourceBudgetExceeded for per-response and aggregate-budget rejection.
- [x] Add focused tests for canceled context, too-small response limit, and exhausted aggregate budget.
- [x] Keep all changes in page_pipeline_test.go; no new test file.
- [ ] Run focused fetcher/HTTP loader/ResourceBudget tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Test/helper commit: f3debe07fdabe0ca98dfbd361cbe250c65c2b66a.
- Production code unchanged; this closes a test-fixture contract gap rather than changing runtime behavior.

## Next increments

- Continue auditing the remaining concurrent fetch test doubles and result validation boundaries.
- Recheck Actions queue state; queued jobs are not validation results.
