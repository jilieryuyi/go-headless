# Stage 1065 — Track observer request-body ownership explicitly

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Finding

The observer cleanup path compared `io.ReadCloser` interface values to infer whether a request-body reader was independently owned. Go interface equality can panic when the dynamic value is not comparable. A valid custom reader implemented as a value type containing a slice is one example.

## Changes

- [x] Add `cloneRequestSnapshotWithOwnership`, returning both the request snapshot and an explicit boolean indicating whether `GetBody` supplied an independent reader.
- [x] Keep `cloneRequestSnapshot` as a compatibility wrapper for existing call sites.
- [x] Use ownership flags in `OnRequest` and `OnRequestError` cleanup instead of comparing Body interface values.
- [x] Remove the redundant `errorRequestBase.Body != request.Body` comparison after the code explicitly resets the base Body to the original request stream.
- [x] Add `TestPageOnRequestSupportsNonComparableRequestBodyReaders` to the existing `page_test.go`. Cover normal dispatch and OnRequest panic followed by OnRequestError dispatch.
- [x] Verify observer-owned clones are closed and the original request body is not closed.
- [x] Keep related coverage in existing files; no new test file.

## Validation

- [ ] Run focused observer lifecycle tests repeatedly.
- [ ] Run the same focused tests under the race detector.
- [ ] Run `go test ./... -count=1 -timeout 10s` and `go vet ./...` when the user's local build environment is ready.
- [ ] CI is intentionally ignored per the current development instruction.

## Commits

- Production ownership tracking: `89775b16a641076385b78877348e071835969d53`.
- Colocated regression: `28014c57e06b163ff2de024fa8c6c5536661edd8`.

No local Go test result is claimed by the repository-editing session.
