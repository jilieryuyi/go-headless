# Stage 806 — OnRequest TLS snapshot isolation

**Status: implementation committed; exact-head verification pending**

## Context

Stage 805 isolated response Trailer and TransferEncoding between OnRequest observers. The Response.TLS field remains a pointer to mutable connection-state metadata, including byte slices and certificate slices. A callback can therefore mutate TLS metadata visible to later observers or the retained transport response.

## Scope

- Give each OnRequest observer an independent TLS ConnectionState snapshot.
- Copy mutable byte slices and nested slices; clone certificate objects and chain slices.
- Add regression coverage in root page_test.go beside page.go.
- Preserve callback order and navigation semantics.

## Acceptance criteria

- [x] Mutating TLS ServerName, TLSUnique, and SignedCertificateTimestamps in one observer does not affect the next observer.
- [x] The original transport TLS state remains unchanged.
- [x] Response.TLS is a distinct pointer per observer.
- [ ] Run focused/full/race tests and vet where execution is available; record exact-head CI without blocking later work.

## Progress log

- 2026-12-20: planned as a follow-up to Stage 805. Stage 805 implementation commit: 367543003e5ac8c29a72193aeab53343da6752f0.
### Implementation checkpoint

- Test commit: 564bc50a5ddc02430ed35b92a9f7ea397aaf244b (root page_test.go).
- Implementation commit: a830c0b5e3accdddfb7856bfea2e7db3aa5bd86d (page.go).
- Each callback now receives a copied TLS ConnectionState; certificate objects, verified chains, SCT byte slices, OCSP response, and TLSUnique are copied.
- Exact-head workflow lookup returned no runs and combined status returned no checks. Local Go test/race/vet have not been run; no passing result is claimed.
### Test coverage follow-up

- Extended the regression to mutate peer certificate and verified-chain certificate serial numbers, confirming certificate objects are cloned rather than merely copying their pointer slices.
- Follow-up test commit: 4f5e540fecf33a5da343cec4650449b98d0f0290 (root page_test.go).
- Exact-head Actions lookup for 4f5e540fecf33a5da343cec4650449b98d0f0290 returned no runs; combined status has no checks. Local Go tests/race/vet remain unrun.

### Formatting follow-up

- Applied gofmt-compatible standard-library import ordering to the TLS regression test; commit aa30537ac23b82ec02fb342282caef85ae10e6d5.
