# Stage 1058 — Verify request snapshot metadata isolation

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Motivation

Stage 1057 switched HTTP response request capture to the shared `cloneRequestSnapshot` helper. That helper also copies less-obvious mutable request metadata, including trailers, transfer encodings, form values, post-form values, and multipart metadata. These fields need explicit regression coverage so future snapshot changes do not silently reintroduce aliasing.

## Changes

- [x] Add a focused `cloneRequestSnapshot` test covering scalar request metadata and an independent URL.
- [x] Verify Header, Trailer, TransferEncoding, Form, PostForm, multipart values, and multipart file-header metadata are isolated from the source request.
- [x] Keep coverage in the existing `page_pipeline_test.go`; no new test file.

## Validation

- [ ] Run the new snapshot isolation test and HTTP loader snapshot regression repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Scope

The test validates metadata cloning, not independent ownership of arbitrary request Body readers or multipart temporary-file storage. Those resources have separate lifecycle constraints and are intentionally not treated as deep-copyable byte values.
