# Stage 799 — Redirect-loop failure preserves committed page

**Status: regression test committed; exact-head verification pending**

## Context

`Navigate` delegates redirect handling to `http.Client.Do`. The standard client stops redirect loops after its configured/default redirect limit. The Page must treat that transport failure as a failed candidate: it must not emit response callbacks or replace the last committed Document, URL, status, headers, or JavaScript Runtime.

## Goals and acceptance criteria

- [ ] Commit a stable page and capture its Document, URL, title, status, headers, and a persistent Runtime global.
- [ ] Add a deterministic redirect endpoint that redirects to itself and counts received requests.
- [ ] Verify Navigate returns a redirect-policy error and the loop is bounded (no unbounded handler requests).
- [ ] Verify the stable committed page state and Runtime remain unchanged.
- [ ] Verify failed redirect-loop candidate emits no OnRequest, OnChange, or OnLoad.
- [ ] Keep the test in root `page_test.go`; update stage archive, master plan, and roadmap.

## Implementation sequence

1. [x] Inspect `Navigate` transport error path and existing redirect/cancellation tests.
2. [x] Archive this plan before implementation.
3. [ ] Add bounded self-redirect regression.
4. [ ] Change production behavior only if the redirect failure can commit state or dispatch callbacks.
5. [ ] Record exact-head Actions status and local test limitations; CI queue/failure does not block development.

## Contract

- Redirect loops are bounded by the HTTP client's redirect policy.
- A failed redirect candidate never replaces committed Page state.
- No final-response callbacks are emitted when `http.Client.Do` fails before a final response is returned.
- The committed Runtime remains usable after redirect-policy failure.

## Constraints

- Use a request counter and bounded assertion rather than sleep.
- Do not assume a particular redirect count beyond the Go client policy's documented behavior; assert a conservative upper bound and nonzero progress.
- Preserve injected HTTP client's redirect policy.
- CI queue/failure does not block continued work.

## Progress

- Base HEAD: `fc6b2fbe7bdcc6fc80b6c7cc273f2dfabce20668`.
- Stage 798 Actions runs were queued at last check.
- Local Go focused/race/full tests and vet are not available through the current connector path.

- Regression test commit: [ef04d3e](https://github.com/jilieryuyi/go-headless/commit/ef04d3e2b4a248c3c05f4e2b099332e767a4afc9).
- The test verifies redirect failure is bounded, preserves the previously committed Document/URL/title/status/headers/Runtime, and emits no OnRequest/OnChange/OnLoad callbacks.
- Exact-head Actions status pending; local Go tests/race/vet remain unrun.

- Regression-head Actions run [50557829875](https://github.com/jilieryuyi/go-headless/actions/runs/50557829875) is queued (run 7012); master-plan run [50557850292](https://github.com/jilieryuyi/go-headless/actions/runs/50557850292) and roadmap run [50557858048](https://github.com/jilieryuyi/go-headless/actions/runs/50557858048) are queued (runs 7014–7015). No local test pass is claimed.
