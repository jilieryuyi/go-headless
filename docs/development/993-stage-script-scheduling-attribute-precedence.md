# Stage 993 — Async/defer scheduling attribute precedence

## Goal

Lock down the HTML script scheduling classification shared by tokenizer discovery and DOM resource discovery before implementing true async/defer execution timing.

## Implementation

- Add a colocated regression in `page_pipeline_test.go` for scripts carrying both `async` and `defer`.
- Assert that `async` takes precedence over `defer` in DOM resource discovery.
- Assert that the incremental tokenizer coordinator places both-attribute scripts in its async queue, keeps defer-only scripts in the deferred queue, and does not execute either at parser-blocking pauses.
- Keep the tests in the existing page-pipeline test file; no new test file is introduced.

## Validation

- [x] Regression test committed on `main`.
- [ ] Run focused and full Go tests, race, vet, CGO-disabled checks, and exact-head Ubuntu/macOS/Windows CI.
- [ ] Fix any failures and record exact-head results.

## Follow-up

This stage does not claim browser-accurate async/defer timing. The next scheduler increment must fetch external async scripts without racing candidate state or request observers, execute async scripts according to fetch completion, and execute deferred scripts after parsing in document order. It must retain navigation cancellation, shared byte budgets, one JS realm, and candidate commit isolation.
