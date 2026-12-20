# Stage 798 — Redirect-chain cancellation and final-response isolation

**Status: plan archived; regression implementation pending**

## Context

Existing coverage verifies that a successful redirect reports the request that produced the final response. Stage 796 verifies cancellation while reading a response body. This stage combines both boundaries: a redirect is followed, the final response begins streaming, then the caller cancels. The redirect chain must not publish intermediate or partial final-response metadata into the committed Page.

## Goals and acceptance criteria

- [ ] Commit a stable page and capture Document identity, URL, title, status, headers, and a persistent Runtime global.
- [ ] Start navigation through a redirect endpoint that redirects to a channel-gated final endpoint.
- [ ] Confirm the final endpoint has started and flushed a partial body before canceling.
- [ ] Verify Navigate returns an error matching `context.Canceled` and the final handler observes request cancellation.
- [ ] Verify the stable committed page state and Runtime remain unchanged and usable.
- [ ] Verify no OnRequest/OnChange/OnLoad callback is emitted for the incomplete final response.
- [ ] Verify redirect response metadata is never exposed as the committed response metadata.
- [ ] Use channels for ordering; keep the test in root `page_test.go`.

## Implementation sequence

1. [x] Inspect existing redirect request identity test and body-read cancellation behavior.
2. [x] Archive this plan before adding regression coverage.
3. [ ] Add deterministic redirect-then-cancel test with a flushed final response.
4. [ ] Make a production fix only if a reproducible metadata, callback, or cancellation defect is found.
5. [ ] Record exact-head Actions status and test limitations; CI queue/failure does not block development.

## Contract

- Redirect responses are intermediate transport responses and never become the committed Page response when a later hop is followed.
- Cancellation during final response-body reading leaves the last committed Page state untouched.
- Incomplete final response candidates do not emit OnRequest, OnChange, or OnLoad.
- The previously committed JavaScript Runtime remains usable.

## Constraints

- No sleep-based synchronization.
- Preserve existing OnRequest semantics: callback runs for the final response only after its body is fully buffered.
- Preserve lock ordering and callback invocation outside locks.
- CI queue/failure does not block subsequent development.

## Progress

- Base HEAD: `a81e3856056a69c6b68146edbfbe79d7dce90583`.
- Stage 797 regression-head Actions run [50557560971](https://github.com/jilieryuyi/go-headless/actions/runs/50557560971) was queued at last check.
- Local Go focused/race/full tests and vet are not available through the current connector path.
