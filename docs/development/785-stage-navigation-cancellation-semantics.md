# Stage 785 — Verify caller cancellation and navigation error semantics

**Status: plan created; implementation in progress**

## Goals

- [ ] Verify a caller-canceled context interrupts an in-flight navigation and preserves the previously committed page.
- [ ] Normalize cancellation errors so callers can use `errors.Is(err, context.Canceled)` and `errors.Is(err, context.DeadlineExceeded)`.
- [ ] Distinguish caller cancellation from supersession while preserving the existing human-readable error behavior where possible.
- [ ] Document cancellation behavior on Page.Navigate.
- [ ] Update roadmap and master development plan.
- [ ] Check exact-head Actions; local Go tests/race/vet unavailable through current connector path.

## Constraints

- Do not let cleanup from an older navigation clear a newer navigation's cancellation handle.
- Keep generation checks even when cancellation is propagated.
- Keep callbacks outside Page locks.
- Keep tests beside page.go in page_test.go.
