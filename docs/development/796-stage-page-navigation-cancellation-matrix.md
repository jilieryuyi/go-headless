# Stage 796 — Page lifecycle cancellation and committed-state matrix

**Status: cancellation regression committed; verification pending**

## Context

Stages 790–795 cover Eval side-effect semantics, notification batching/reentrancy, Runtime recovery, Eval/Navigate overlap, and superseding-candidate failure isolation. Existing lifecycle tests cover successful event order, failed script candidates, request snapshots, and latest-navigation-wins. This stage adds the missing explicit cancellation matrix at the navigation response boundary and verifies that cancellation cannot partially publish candidate metadata or lifecycle events.

## Goals and acceptance criteria

- [ ] Start from a fully committed page with a persistent JavaScript global, URL, status, headers, and Document identity.
- [ ] Begin a replacement navigation whose response body is deliberately streamed in chunks and held by a channel.
- [ ] Cancel the caller context after the response has started but before the full document body is available.
- [ ] Verify Navigate returns an error matching `context.Canceled`.
- [ ] Verify the prior committed Document, URL, title, status, headers, and JavaScript realm remain intact.
- [ ] Verify canceled candidate emits no OnChange or OnLoad; document OnRequest timing/behavior explicitly according to response receipt.
- [ ] Verify a subsequent Eval can still mutate the old committed Document.
- [ ] Ensure test synchronization uses channels, not sleeps.
- [ ] Keep test in root `page_test.go`; update stage archive, master plan, and roadmap.

## Implementation sequence

1. [x] Inspect current lifecycle, response-read, cancellation, and candidate commit boundaries.
2. [x] Archive this plan before implementation.
3. [ ] Add deterministic streaming-response cancellation regression.
4. [ ] Make the smallest production fix only if a reproducible state leak or incorrect event is found.
5. [ ] Record exact-head CI status and local test availability honestly; continue if CI is queued or failing.

## Contract

- Caller cancellation before navigation commit never replaces the active page state.
- Cancellation during response-body reading returns an error wrapping the caller context error.
- The previous Document/Runtime/URL/status/headers remain one coherent committed snapshot.
- A canceled candidate never emits post-commit OnChange or OnLoad events.
- The old committed Runtime remains usable after candidate cancellation.

## Constraints

- Use `io.Pipe` or explicit channel-gated response writes for deterministic body streaming.
- Avoid timing-only synchronization and avoid assertions about callback order not guaranteed by the implementation.
- Preserve lock order (`navMu` then `jsMu` at commit).
- Keep tests colocated in root `page_test.go`.
- CI queue/failure does not block subsequent development.

## Progress

- Base HEAD: `16eca08eb4724b50a1491da1193557858e16d704`.
- Stage 795 regression-head Actions run [50557327281](https://github.com/jilieryuyi/go-headless/actions/runs/50557327281) was queued at last check.
- Local Go focused/race/full tests and vet are not available through the current connector path.

- Regression test commit: [96a6684](https://github.com/jilieryuyi/go-headless/commit/96a6684ce930fba462ff35bad70606caa38c4771).
- The test asserts the prior Document identity, URL/title/status/headers, and persistent JS realm survive cancellation; no OnRequest/OnChange/OnLoad callbacks run for the incomplete response.
- Exact-head Actions status pending; local Go tests/race/vet remain unrun.

- Regression-head Actions run [50557468946](https://github.com/jilieryuyi/go-headless/actions/runs/50557468946) is queued (run 6987); master-plan commit run [50557492675](https://github.com/jilieryuyi/go-headless/actions/runs/50557492675) is queued (run 6989). Roadmap-head lookup has not returned a run yet. No local test pass is claimed.
