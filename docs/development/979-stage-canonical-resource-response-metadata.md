# Stage 979 — Canonical resource response metadata snapshots

## Problem

`ResourceResponse` exposes canonical top-level request, final URL, status, headers, and body alongside an optional `http.Response` snapshot. The external script path previously passed the nested response directly to request observers. A custom fetcher could therefore provide contradictory nested metadata, causing observers to see a different status, URL, headers, or body from the values used by script loading.

The HTTP loader also returned the caller's `ResourceRequest` by shallow copy, leaving its URL and header map shared with caller-owned data.

## Implementation

- Clone the original resource request URL and header map when producing the loader response snapshot.
- Preserve the original request URL in `ResourceResponse.Request`; preserve the final redirected URL in `FinalURL` and `Response.Request.URL`.
- Before external-script request notification, construct an isolated response snapshot whose status, headers, body, and request URL come from the canonical `ResourceResponse` fields.
- Continue to use the canonical body and status for execution and HTTP status validation.

## Regression coverage

- Extended `TestHTTPResourceLoaderRedirectAndBudget` to check the original request URL, final response request URL, matching status/headers, and matching response body snapshot.
- Tests remain in `page_pipeline_test.go`.

## Follow-up

A custom fetcher deliberately returning contradictory nested response metadata should receive a dedicated observer-boundary regression once the request observer contract is exposed cleanly to the test harness.

## Status

Implementation and colocated regression committed. Focused/full tests, race, vet, CGO-disabled checks, and exact-head Linux/macOS/Windows CI remain pending.
