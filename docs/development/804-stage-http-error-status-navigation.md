# Stage 804 — HTTP error status responses remain navigable documents

**Status: regression test committed; exact-head verification pending**

## Context

Stage 803 covers response-body read and size-limit failures before request notification and page commit. A separate HTTP navigation boundary is the response status itself: an HTTP 4xx/5xx response is still a completed HTTP exchange with a readable representation. Browser-style navigation should expose its status and headers while parsing and committing the returned document, rather than treating every non-2xx status as a transport failure.

## Goals and acceptance criteria

- [x] Cover representative 4xx and 5xx responses with valid HTML bodies.
- [x] Verify Navigate succeeds and installs each response document.
- [x] Verify Page.StatusCode and Page.ResponseHeaders reflect the committed response, not the previous page.
- [x] Verify OnRequest receives the response status and a readable body snapshot.
- [x] Verify OnLoad runs after the corresponding error document is installed.
- [x] Keep Page regression tests in root page_test.go beside page.go.
- [x] No production change needed: current behavior already treats HTTP error status responses as navigable documents.
- [ ] Record focused/full/race/vet and exact-head Actions evidence; CI queue/failure does not block later work.

## Implementation sequence

1. [x] Inspect Page.Navigate response handling and existing lifecycle tests.
2. [x] Archive this incremental plan before implementation.
3. [x] Add a Page navigation regression for 404 and 503 HTML responses.
4. [ ] Run focused tests where possible; otherwise explicitly record execution as unavailable.
5. [x] Update this archive, docs/development/000-development-plan.md, and docs/roadmap.md.
6. [x] Record exact-head Actions status without treating queued/failed checks as a development gate.

## Test design

Use an httptest server that returns distinct HTML titles, status codes, and response headers for the selected paths. Register OnRequest and OnLoad observers and assert callback ordering against the committed document. Re-read the OnRequest body snapshot to ensure callback consumption does not affect the navigation document or another observer. Reuse the Page across the 4xx and 5xx responses to verify metadata replacement.

## Initial inspection

- Page.Navigate currently buffers the response body and proceeds to notifyRequest, parse, script execution, and commit without rejecting non-2xx status codes.
- This is consistent with browser navigation semantics; the missing coverage is the regression risk.
- Current GitHub connector path does not provide local Go execution; do not claim local tests passed.

## Progress log

- 2026-12-20: inspected Page.Navigate and adjacent Page lifecycle tests; no production defect identified.
- 2026-12-20: archived the Stage 804 plan before adding regression coverage.
- 2026-12-20: added `TestPageNavigatesHTTPErrorStatusDocuments` in `page_test.go`; it covers 404 and 503 response bodies, committed status/headers, and request-before-load lifecycle ordering. No production change indicated.

## Verification

- Focused/full/race/vet: not run locally through the current GitHub connector path.
- Regression test commits: [d7ee588](https://github.com/jilieryuyi/go-headless/commit/d7ee5887533f5793f9b25cb62986899a079ba8ff) and [b353c3c](https://github.com/jilieryuyi/go-headless/commit/b353c3cb380aabf998f028632fdd384fb152c7e2).
- Initial exact-head GitHub Actions run [50572260919](https://github.com/jilieryuyi/go-headless/actions/runs/50572260919) is queued (run 7053); all three OS jobs were queued at last inspection. Follow-up commit Actions run [50572317226](https://github.com/jilieryuyi/go-headless/actions/runs/50572317226) is queued (run 7059); no passing result is claimed.
