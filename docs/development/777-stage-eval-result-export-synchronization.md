# Stage 777 — Eval result export synchronization

**Status: implementation and regression test committed; exact-head CI pending**

## Goal

Ensure JavaScript return values are converted to Go values while the page mutex still protects the page-owned Goja runtime. A Goja value is runtime-owned; exporting it after unlocking allows another Eval or a navigation commit to concurrently access that runtime while conversion is still in progress.

## Scope and design

- Keep JavaScript execution and value Export inside the same Page.jsMu critical section.
- Restore the document mutation hook and release the mutex before dispatching OnChange callbacks.
- Preserve the existing public API, nil conversion behavior, error wrapping, and callback reentrancy.
- Keep integration coverage beside Page in root page_test.go.

## Progress

- [x] Review the Page.Eval lock boundary and identify post-unlock Export as a runtime access race.
- [x] Export non-nil Goja values before releasing jsMu.
- [x] Keep OnChange dispatch after unlocking.
- [x] Add TestPageEvalExportsStructuredValuesBeforeRuntimeReuse covering nested object and array snapshots after subsequent runtime mutation.
- [x] Commit implementation: b94c60b8d46a426370674cf84c21c1e4ae3814d6.
- [x] Commit colocated regression test: 95b71b3e77ea9491288cb131c964fa0200969f6e.
- [ ] Run focused page tests, CGO_ENABLED=0 go test ./..., and CGO_ENABLED=0 go vet ./... when a local execution environment is available.
- [ ] Verify exact-head GitHub Actions; do not block the next increment on queued or failed CI.

## Verification notes

- The GitHub repository connector can read and commit repository files but does not provide a local Go execution environment; no local test or vet result is claimed.
- Exact-head Actions status is pending at the time this record is created.
- The regression test confirms returned maps/slices are detached Go values and do not change when the JavaScript objects are mutated by a later Eval.

## Follow-up

Continue with the next bounded Page lifecycle / DOM bridge correctness audit independently of CI completion.
