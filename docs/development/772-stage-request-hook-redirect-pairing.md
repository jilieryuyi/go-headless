# Stage 772 — Match request hooks to the response-producing request

**Status: IMPLEMENTED — exact-head CI pending**

## Context

The navigation and external-script loaders currently call `OnRequest` with the request originally passed to `http.Client.Do`. When the HTTP client follows redirects, the returned response belongs to the final redirected request (`Response.Request`), so the callback can receive a request/response pair whose URLs do not match.

## Acceptance criteria

- [x] When `Response.Request` is available, pass that request to `OnRequest`; retain the original request as a fallback.
- [x] Preserve request cloning, response-header isolation, independently readable response bodies, and callback ordering.
- [x] Add a redirect regression test in `page_test.go` beside the existing request-hook tests.
- [x] Document that this hook observes the response returned by the configured HTTP client; redirect-hop interception is not promised by this increment.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`; record exact-head CI independently of subsequent work.

## Implementation sequence

1. [x] Inspect the current `main` head and request-hook dispatch path.
2. [x] Archive this plan and update the master plan / roadmap before implementation.
3. [x] Correct request/response association without changing response-body ownership.
4. [x] Add colocated redirect coverage and update API documentation.
5. [ ] Verify locally where possible and record exact-head CI status.

## Constraints

- Work directly on `main`; do not create a feature branch.
- Keep page lifecycle and network-hook tests in `page_test.go`.
- Do not buffer or consume the callback's response in a way that affects parsing or script execution.
- CI queue delays or failures must not block the next planned increment.

## Progress

- [x] Baseline inspected: `main` at `17851971e6d145b44aea848ce316f3b252ff55a9`.
- [x] Confirmed that `Page.notifyRequest` receives the original request even when `Response.Request` identifies a redirected request.
- [x] Implementation committed in `90b0918995fc787cbf86ed7d3c01a31e002357bf`; regression test and docs included.
- [ ] Exact-head Actions run [50552829435](https://github.com/jilieryuyi/go-headless/actions/runs/50552829435) was queued at last check; local Go toolchain verification unavailable.
