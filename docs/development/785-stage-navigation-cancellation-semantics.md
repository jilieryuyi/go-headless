# Stage 785 — Verify caller cancellation and navigation error semantics

**Status: plan created; implementation in progress**

## Goals

- [x] Verify caller cancellation interrupts an in-flight request and preserves the previously committed page (TestPageCallerCancellationPreservesCommittedPage).
- [x] Wrap caller cancellation causes so errors.Is can identify context.Canceled / context.DeadlineExceeded.
- [x] Distinguish caller cancellation from supersession using a generation-aware error helper.
- [x] Document cancellation behavior and errors.Is semantics on Page.Navigate.
- [x] Update roadmap and master development plan (commits e98d60d and 8bfbb94).
- [ ] Check exact-head Actions; local Go tests/race/vet unavailable through current connector path.

## Constraints

- Do not let cleanup from an older navigation clear a newer navigation's cancellation handle.
- Keep generation checks even when cancellation is propagated.
- Keep callbacks outside Page locks.
- Keep tests beside page.go in page_test.go.


## Commits

- Caller cancellation and error wrapping: 4ec9a4a0e1a2d9fb920a88cf0bf6636dc8a22f02.
- Caller cancellation regression: 3ad8ad0790b0d50dc43ea5a36a5e09cb34056244.
- Distinguish supersession: cad6b15104e1ba94823c0e14053e342f32c86d34.
- API documentation: 0ab32d162018508e3399d82457464f00d03cd041.
- Local Go tests/race/vet were not run; no passing result is claimed.
