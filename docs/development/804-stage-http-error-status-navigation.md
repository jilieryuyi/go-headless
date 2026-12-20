# Stage 804 — HTTP error status responses remain navigable documents

**Status: plan archived; implementation pending**

## Context

Stage 803 covers response-body read and size-limit failures before request notification and page commit. A separate HTTP navigation boundary is the response status itself: an HTTP 4xx/5xx response is still a completed HTTP exchange with a readable representation. Browser-style navigation should expose its status and headers while parsing and committing the returned document, rather than treating every non-2xx status as a transport failure.

## Goals and acceptance criteria

- [ ] Cover representative 4xx and 5xx responses with valid HTML bodies.
- [ ] Verify Navigate succeeds and installs each response document.
- [ ] Verify Page.StatusCode and Page.ResponseHeaders reflect the committed response, not the previous page.
- [ ] Verify OnRequest receives the response status and a readable independent body snapshot.
- [ ] Verify OnLoad runs after the corresponding error document is installed.
- [ ] Keep Page regression tests in root page_test.go beside page.go.
- [ ] Change production code only if tests demonstrate a behavior defect.
- [ ] Record focused/full/race/vet and exact-head Actions evidence; CI queue/failure does not block later work.

## Implementation sequence

1. [x] Inspect Page.Navigate response handling and existing lifecycle tests.
2. [x] Archive this incremental plan before implementation.
3. [ ] Add a table-driven Page navigation regression for 404 and 503 HTML responses.
4. [ ] Run focused tests where possible; otherwise explicitly record execution as unavailable.
5. [ ] Update this archive, docs/development/000-development-plan.md, and docs/roadmap.md.
6. [ ] Record exact-head Actions status without treating queued/failed checks as a development gate.

## Test design

Use an httptest server that returns distinct HTML titles, status codes, and response headers for the selected paths. Register OnRequest and OnLoad observers and assert callback ordering against the committed document. Re-read the OnRequest body snapshot to ensure callback consumption does not affect the navigation document or another observer. Reuse the Page across the 4xx and 5xx responses to verify metadata replacement.

## Initial inspection

- Page.Navigate currently buffers the response body and proceeds to notifyRequest, parse, script execution, and commit without rejecting non-2xx status codes.
- This is consistent with browser navigation semantics; the missing coverage is the regression risk.
- Current GitHub connector path does not provide local Go execution; do not claim local tests passed.

## Progress log

- 2026-12-20: inspected Page.Navigate and adjacent Page lifecycle tests; no production defect identified.
- 2026-12-20: archived the Stage 804 plan before adding regression coverage.

## Verification

- Focused/full/race/vet: pending.
- Exact-head GitHub Actions: pending.
