# Stage 814 — External script request and response lifecycle

**Status: planned**

## Context

External classic scripts are fetched through Page.fetchScript and dispatched through the same OnRequest observers as navigation responses. Existing tests cover basic notification and body readability, but not redirect request/response pairing, observer-local body closure, or response-body cleanup when callbacks panic.

## Scope

- Verify redirect callbacks receive the final request URL and a response whose Request points to that same URL.
- Verify one observer may read and close its response snapshot without affecting another observer or script execution.
- Verify underlying navigation and external-script response bodies are closed when an OnRequest callback panic unwinds navigation.
- Keep Page regressions in root page_test.go; do not change production code unless a test exposes a defect.

## Acceptance criteria

- [ ] Redirected script callbacks receive the final request and response URL consistently.
- [ ] Each observer gets an independent readable response body; closing one does not affect another observer or script execution.
- [ ] Underlying navigation and external-script response bodies close exactly once on panic paths.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after auditing javascript.go fetchScript and existing external-script tests.
