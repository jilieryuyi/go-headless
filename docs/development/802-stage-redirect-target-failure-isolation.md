# Stage 802 — Redirect target validation and transport failure isolation

**Status: regression tests committed; exact-head verification pending**

## Context

Stages 798–801 cover cancellation, redirect loops, superseding navigation, and caller policy rejection. This stage closes the remaining `http.Client.Do` failure paths caused by malformed redirect targets, unsupported redirect schemes, and transport connection failures.

## Goals and acceptance criteria

- [x] Cover a malformed `Location` header that makes the redirect target unparsable.
- [x] Cover a redirect to an unsupported URL scheme.
- [x] Cover a redirect to a target whose listener has been closed (connection failure).
- [x] For each failure, preserve the previously committed Document identity, URL, title, status, response headers, and usable JavaScript Runtime.
- [x] For each failed candidate, emit no OnRequest, OnChange, or OnLoad callbacks.
- [x] Keep Page tests in root `page_test.go`, alongside `page.go`.
- [ ] Update this archive, the master development plan, and roadmap with progress and exact-head CI status.

## Implementation sequence

1. [x] Inspect `Page.Navigate`, existing redirect failure coverage, and current main-branch files.
2. [x] Archive this plan before implementation.
3. [ ] Add focused regression tests for malformed Location, unsupported redirect scheme, and connection failure.
4. [ ] Change production code only if a test demonstrates an invariant violation.
5. [ ] Record exact commit Actions status; queued or failed CI must not block the next stage.
6. [ ] Record local focused/race/full tests and vet accurately; do not claim unexecuted tests passed.

## Test design

- Use `httptest.Server` to seed a committed baseline and serve redirect responses.
- Write malformed `Location` directly to the response header (avoid helper behavior that may normalize it).
- Use `file:///...` for unsupported redirected scheme.
- Create then close a target test server to produce a deterministic refused connection.
- Assert error presence and preservation of committed page/runtime; callback counters must remain zero.
- Use bounded timeouts only as deadlock guards, not as ordering synchronization.

## Progress

- Code-path inspection: `http.Client.Do` returns redirect URL/policy/transport errors before body buffering, `OnRequest`, parsing, or commit. Existing commit boundary should preserve active page state; tests will pin the behavior.
- Test file: root `page_test.go`.
- Local Go test execution is not available through the current GitHub connector workflow; no local pass is claimed.

## Completion and verification

- Regression test commit: [9c8cfe7](https://github.com/jilieryuyi/go-headless/commit/9c8cfe7005373bfbb9ac65acbf5cfb31403498b2).
- Added one table-driven test with three independent subtests. Each seeds a stable page, checks error return, verifies committed Document/URL/title/status/headers, confirms no OnRequest/OnChange/OnLoad callbacks, and evaluates the persistent Runtime.
- No production code change was needed: malformed redirect parsing, unsupported redirect transport, and refused connection all fail inside `http.Client.Do`, before response buffering, callbacks, parsing, or commit.
- Actions lookup for exact regression commit returned no workflow runs; this is not a passing CI result.
- Local focused/race/full Go tests and vet were not executed; no passing result is claimed.

### Actions follow-up

- Archive commit Actions run [50558323688](https://github.com/jilieryuyi/go-headless/actions/runs/50558323688) is queued (run 7037).
- Regression test commit `9c8cfe7005373bfbb9ac65acbf5cfb31403498b2` had no workflow run returned by the exact-head lookup.
- Local focused/race/full Go tests and vet remain unrun; no pass is claimed.
