# Stage 1040 — Guard empty top-level navigation responses

**Status: guard and regression test committed; runtime validation and exact-head CI pending.**

## Finding

An audit of direct ResourceFetcher.Fetch calls in page.go found that the main document navigation path dereferenced resource.Body immediately after a successful Fetch call. Unlike stylesheet, CSS import, and image loading paths, it did not reject a nil response. A custom or faulty Fetcher returning (nil, nil) could therefore panic the navigation flow.

## Changes

- [x] Reject a nil main-document ResourceResponse with errResourceFetcherEmptyResponse.
- [x] Wrap the sentinel with navigation context so callers can use errors.Is.
- [x] Add TestNavigateRejectsEmptyDocumentResourceResponse using an injected Fetcher returning (nil, nil).
- [x] Reuse page_test.go; no new test file.
- [ ] Run focused navigation and fetcher tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Production guard commit: 8ef136467ce2eae5bc59afd7c6c0baf8a1d0839e.
- Regression test commit: 81ba7422a0435d96d26188375d9b1b6edc5cf062.
- No additional test file was created.

## Next increments

- Review ResourceResponse.Response snapshots for consistency with the top-level StatusCode, Header, FinalURL, and Body fields.
- Recheck Actions status; queued jobs are not validation results.
