# Stage 806 — OnRequest TLS snapshot isolation

**Status: planned**

## Context

Stage 805 isolated response Trailer and TransferEncoding between OnRequest observers. The Response.TLS field remains a pointer to mutable connection-state metadata, including byte slices and certificate slices. A callback can therefore mutate TLS metadata visible to later observers or the retained transport response.

## Scope

- Give each OnRequest observer an independent TLS ConnectionState snapshot.
- Copy mutable byte slices and nested slices; clone certificate objects and chain slices.
- Add regression coverage in root page_test.go beside page.go.
- Preserve callback order and navigation semantics.

## Acceptance criteria

- [ ] Mutating TLS ServerName, TLSUnique, and SignedCertificateTimestamps in one observer does not affect the next observer.
- [ ] The original transport TLS state remains unchanged.
- [ ] Response.TLS is a distinct pointer per observer.
- [ ] Run focused/full/race tests and vet where execution is available; record exact-head CI without blocking later work.

## Progress log

- 2026-12-20: planned as a follow-up to Stage 805. Stage 805 implementation commit: 367543003e5ac8c29a72193aeab53343da6752f0.