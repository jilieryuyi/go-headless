# Stage 1013 — Reject queued Runtime requests after parent cancellation

**Status: FIX AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING**

## Finding

The owner loop selects between its parent Context and the unbuffered request handoff. If both become ready together, Go may select the request case. Before this stage, that branch checked the explicit stop channel and the request's own Context, but did not recheck the owner parent Context. A request waiting behind an active callback could therefore begin after owner cancellation.

## Completed

- [x] Recheck ctx.Err() immediately after receiving a request and before generation validation or callback execution.
- [x] Return the parent-context error to the received request and terminate the owner.
- [x] Add TestPageRuntimeOwnerDoesNotStartQueuedRequestAfterParentCancellation beside existing Runtime-owner lifecycle tests in page_pipeline_test.go.
- [x] Exercise the queued-request handoff/cancellation interleaving repeatedly and assert that the second callback never runs.
- [x] Avoid creating a separate test file.

## Pending validation

- [ ] Run the new regression repeatedly.
- [ ] Run CGO_ENABLED=0 go test ./....
- [ ] Run race tests and go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; fix any failures before marking the stage complete.

## Change record

- Fix commit: 360c8ed51543fcd18408c57656c739f6e4cd36b8.
- Regression commit: 3154d57774b077ac3af792920b53577ba6742c86.
- CI and local test execution have not yet been confirmed; no passing result is claimed.
