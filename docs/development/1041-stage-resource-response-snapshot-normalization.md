# Stage 1041 — Normalize HTTP response snapshots from canonical resource data

**Status: normalization and regression coverage committed; runtime validation and exact-head CI pending.**

## Findings

The built-in HTTPResourceLoader already creates consistent snapshots, including redirect-aware URL semantics: ResourceResponse.Request.URL retains the original request URL, while Response.Request.URL identifies the final URL. These are intentionally different and must not be treated as a conflict.

However, custom ResourceFetcher implementations may supply a non-nil Response snapshot whose StatusCode, Status, Header, Request, or Body disagrees with the top-level ResourceResponse fields. Page state and parsing use the top-level fields, while request observers could receive conflicting response metadata. This makes the observer view inconsistent with the actual loaded resource.

## Changes

- [x] Add resourceHTTPResponseSnapshot, which preserves ancillary protocol metadata but derives StatusCode, Status, Header, Body, ContentLength, and response Request identity from canonical ResourceResponse fields.
- [x] Use the shared normalizer for document, ordinary stylesheet, image, blocking stylesheet, and CSS-import observer paths.
- [x] Preserve the distinction between original request URL and final response URL.
- [x] Add TestResourceHTTPResponseSnapshotUsesCanonicalResourceFields with intentionally conflicting optional Response fields.
- [x] Assert normalized status code/text, headers, final URL, method, request headers, and body.
- [x] Reuse page_pipeline_test.go; no new test file.
- [ ] Run focused resource loader and navigation tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Shared normalizer and observer call-site updates: a6d1d53e892bdde619b23900eadb59fb7d483202 and 078bec726ca01cee562f459a1903f821f5daa1f3.
- Status text normalization: 0f9c2615a740cc3aa3523c5e3892802390c88a65.
- Regression test: a6cce278bea4d477f72b5c1d777da960e75eaa78 and 143d73b4a6da1a833d7b1eb6a14aef634ce6528b.

## Next increments

- Audit response snapshot request identity and optional nil fields in all event paths, particularly custom fetchers with incomplete ResourceRequest metadata.
- Recheck Actions status; queued jobs are not validation results.
