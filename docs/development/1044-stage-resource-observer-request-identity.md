# Stage 1044 — Preserve known request identity across resource observer paths

**Status: implementation and regression coverage committed; runtime validation and exact-head CI pending.**

## Findings

The request observer already rejects unknown URLs and can preserve a valid call-site request. However, stylesheet, image, and CSS-import callers replaced that request whenever a custom fetcher returned a non-nil response request, even if its URL was nil. This discarded the known resource URL before the observer's fallback guard could run.

## Changes

- [x] Add a shared selector that prefers the response-producing request only when its URL is present.
- [x] Keep the call-site request when response request metadata is absent or incomplete.
- [x] Apply the selector consistently to stylesheet, image, CSS-import, and shared loaded-resource notification paths.
- [x] Add table-driven tests for nil response, nil response request, missing response request URL, and valid redirected response request.
- [x] Reuse page_test.go; no new test file.
- [ ] Run focused observer/navigation/resource tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Next increments

- Exercise malformed custom-fetcher metadata end-to-end for stylesheet, image, and CSS-import requests.
- Continue the broader resource observer contract audit, including request method/header snapshots.
- Recheck Actions status; queued jobs are not validation results.
