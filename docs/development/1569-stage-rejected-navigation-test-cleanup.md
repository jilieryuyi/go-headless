# Stage 1569 — prevent rejected-navigation test cleanup from hanging

Date: 2026-12-23

## Symptom

The local full-suite command reported a 10-second timeout in
`TestPageRejectedNavigationIntentsDoNotSupersedeActiveNavigation`.

## Finding

The test's HTTP handler intentionally blocks the valid in-flight navigation on
`releaseValid`. The test only released that channel on its normal path. If any
earlier assertion failed (including either rejected-URL validation assertion),
the deferred `httptest.Server.Close` waited for the still-blocked handler.
That cleanup deadlock masked the original assertion with a global test-timeout
panic, making the reported failure misleading.

## Change

- Added an idempotent `releaseValidResponse` closure using `sync.Once`.
- Registered cleanup immediately after the server so it runs before
  `httptest.Server.Close` and releases the handler on every exit path.
- Reused the same closure on the normal path to avoid double-close panics.
- Kept the regression in existing `page_test.go`; no new test file.
- No production navigation behavior was changed because the truncated timeout
  output did not establish a production deadlock.

## Validation

- Source change committed directly to `main`.
- Local focused test and full `go test ./... -count=1 -v -timeout 10s`
  have not been run in this environment; validation remains pending.
- CI is intentionally ignored.
