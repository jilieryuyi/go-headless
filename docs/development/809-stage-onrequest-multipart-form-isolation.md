# Stage 809 — OnRequest multipart form snapshot semantics

**Status: implementation committed; verification pending**

## Context

Request.MultipartForm is a pointer to multipart.Form, which contains mutable Value and File maps. File entries contain *multipart.FileHeader values whose exported Filename/Header/Size metadata can be changed. FileHeader also carries unexported backing-store state; shallow-copying it preserves the same temporary file, and calling Form.RemoveAll on one copy can remove files still needed by another observer. Therefore a naive deep copy is unsafe.

## Scope

- Define and test isolation for MultipartForm.Value, File map/slices, FileHeader metadata, and MIME headers.
- Preserve file Open behavior by retaining the FileHeader backing-store fields through a struct copy; clone exported Header metadata and pointer containers.
- Explicitly document that underlying FileHeader backing storage and RemoveAll ownership remain shared; observers must not call RemoveAll on callback snapshots. A later design stage may introduce independently owned backing files and cleanup lifecycle.
- Keep Page regression tests beside page.go in root page_test.go.

## Acceptance criteria

- [x] Each observer receives a distinct MultipartForm pointer and independent Value map/value slices.
- [x] File map/slices and FileHeader pointers are distinct; mutating Filename, Size, or Header does not affect later observers.
- [x] FileHeader.Open continues to read the original uploaded bytes.
- [x] The original transport request metadata remains unchanged.
- [x] Shared backing-file/RemoveAll limitation is explicit in code comments and this plan.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Non-goals

- Independent temporary-file ownership or safe per-observer Form.RemoveAll semantics.
- Cloning request Body or changing multipart parsing.

## Progress log

- 2026-12-20: planned after auditing Go multipart.FileHeader's unexported backing-store state; a shallow struct copy is required to preserve Open, but does not create independent temp-file ownership.
### Implementation checkpoint

- Test commit: 9098a9b00aa5b0e6a48f2a5d7145440bb2ec31de (root page_test.go).
- Implementation commit: c920fbb34e924ac7e842761fb2e9a1ad9c9bcc4f (page.go).
- Test import formatting commit: 65ffefc3dc992c9d4bf7c9457a3490301b65e4b7.
- cloneMultipartForm independently copies Value maps/value slices, File maps/slices, FileHeader structs, and MIME headers. FileHeader unexported backing-store fields remain shared to preserve Open; callbacks must not call RemoveAll on snapshots.
- Exact-head Actions lookup returned no runs and combined status returned no checks. Local Go tests/race/vet remain unrun; no passing result is claimed.