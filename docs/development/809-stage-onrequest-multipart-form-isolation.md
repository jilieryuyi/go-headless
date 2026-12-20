# Stage 809 — OnRequest multipart form snapshot semantics

**Status: planned**

## Context

Request.MultipartForm is a pointer to multipart.Form, which contains mutable Value and File maps. File entries contain *multipart.FileHeader values whose exported Filename/Header/Size metadata can be changed. FileHeader also carries unexported backing-store state; shallow-copying it preserves the same temporary file, and calling Form.RemoveAll on one copy can remove files still needed by another observer. Therefore a naive deep copy is unsafe.

## Scope

- Define and test isolation for MultipartForm.Value, File map/slices, FileHeader metadata, and MIME headers.
- Preserve file Open behavior by retaining the FileHeader backing-store fields through a struct copy; clone exported Header metadata and pointer containers.
- Explicitly document that underlying FileHeader backing storage and RemoveAll ownership remain shared; observers must not call RemoveAll on callback snapshots. A later design stage may introduce independently owned backing files and cleanup lifecycle.
- Keep Page regression tests beside page.go in root page_test.go.

## Acceptance criteria

- [ ] Each observer receives a distinct MultipartForm pointer and independent Value map/value slices.
- [ ] File map/slices and FileHeader pointers are distinct; mutating Filename, Size, or Header does not affect later observers.
- [ ] FileHeader.Open continues to read the original uploaded bytes.
- [ ] The original transport request metadata remains unchanged.
- [ ] Shared backing-file/RemoveAll limitation is explicit in code comments and this plan.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Non-goals

- Independent temporary-file ownership or safe per-observer Form.RemoveAll semantics.
- Cloning request Body or changing multipart parsing.

## Progress log

- 2026-12-20: planned after auditing Go multipart.FileHeader's unexported backing-store state; a shallow struct copy is required to preserve Open, but does not create independent temp-file ownership.