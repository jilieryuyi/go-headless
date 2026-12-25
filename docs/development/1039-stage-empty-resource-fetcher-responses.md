# Stage 1039 — Reject empty ResourceFetcher responses

**Status: production guard and regression tests committed; runtime validation and exact-head CI pending.**

## Finding

The page image-loading caller already had a defensive nil-response branch, but fetchResourceBatch returned a nil response with nil error unchanged. This allowed a broken ResourceFetcher implementation to look successful to generic batch callers and required each caller to duplicate the defensive check.

## Changes

- [x] Introduce errResourceFetcherEmptyResponse as a stable sentinel.
- [x] Convert (nil, nil) from ResourceFetcher.Fetch into the sentinel in sequential and concurrent batch paths.
- [x] Add an empty-response test fetcher and cover both execution modes with two requests each.
- [x] Assert every result has the sentinel error and a nil response.
- [x] Keep test coverage in page_pipeline_test.go; no new test file.
- [ ] Run focused batch/fetcher tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Production guard commit: 78a3c24216b58330d071545096ded9558e9ae71a.
- Regression test commit: e586f6eb7b89a0e1962e4e89e0d2f1083f3ac369.
- No additional test file was created.

## Next increments

- Review malformed ResourceResponse values (missing request/final URL/header) and determine which invariants are required by downstream consumers.
- Recheck Actions status; queued jobs are not validation results.
