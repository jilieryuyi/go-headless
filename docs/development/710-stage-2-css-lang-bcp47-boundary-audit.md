# Stage 710 — BCP 47 :lang() canonicalization boundary audit

**Status: IN PROGRESS — regression tests committed; exact-head CI pending**

## Context

Stage 709 added BCP 47 canonicalization on top of RFC 4647 extended filtering. Its final fixed-head Go test/vet and CSS fuzz workflows both completed successfully. Before moving away from language selectors, audit the boundary cases where canonicalization and extended filtering interact: grandfathered tags, private-use sequences, extensions, variants, and wildcard language ranges. This stage must preserve valid-but-unregistered subtags and must not infer ambiguous subtag roles.

## Scope and acceptance criteria

- [ ] Audit canonicalization of grandfathered and redundant BCP 47 tags using the existing x/text v0.23 implementation.
- [ ] Audit private-use-only and private-use extension sequences without accidentally converting them into ordinary language tags.
- [ ] Verify extension singleton boundaries remain respected by RFC 4647 extended filtering after canonicalization.
- [ ] Verify variants and extension payloads are preserved unless BCP 47 canonicalization explicitly changes them.
- [ ] Verify wildcard ranges retain wildcard positions and only canonicalize subtags whose roles are unambiguous.
- [ ] Verify canonicalization is stable/idempotent and malformed tags/ranges remain non-matching.
- [ ] Add focused regression coverage in root `css_test.go`; keep all CSS language tests together.
- [ ] Change production code only when a failing regression and source audit demonstrate a defect.
- [ ] Track exact-head Go test/vet and CSS fuzz independently; CI failures do not block subsequent work.

## Implementation plan

1. Inspect the current Stage 709 canonicalization helpers and the exact x/text v0.23 behavior for grandfathered, private-use, variant, and extension forms.
2. Add focused tests for tag canonicalization, range canonicalization, wildcard preservation, extension singleton boundaries, and idempotence.
3. Run targeted Go tests and inspect any failures; correct test expectations against BCP 47 / RFC 4647 semantics before changing production code.
4. If a production defect is reproduced, fix the smallest helper in `css.go` and add a regression beside the existing language tests in `css_test.go`.
5. Run Go test/vet and bounded CSS fuzz; record each result independently.
6. Update this record, the total development plan, and roadmap with commits and final status.

## Progress

- [x] Stage plan archived before implementation.
- [x] Verified Stage 709's final Go test/vet run `50475743610` passed and CSS fuzz run `50475743607` passed.
- [x] Audited the existing canonicalization and RFC 4647 matcher helpers; extension singletons cannot be skipped, while a wildcard may consume a singleton.
- [x] Added canonicalization idempotence coverage for grandfathered, extlang, variant, extension, and private-use tag forms in root `css_test.go` (commit `17c9621d78f5e78885495e66a8bf68f8ca11db6e`).
- [x] Added wildcard-range idempotence/position-preservation and extension-singleton matching regressions in root `css_test.go` (commit `17c9621d78f5e78885495e66a8bf68f8ca11db6e`).
- [ ] Review test outcomes; production changes only if a defect is reproduced.
- [x] Exact-head Go test/vet run `50484258902` passed on Ubuntu, macOS, and Windows.
- [ ] Bounded CSS fuzz run `50484258883` remains in progress.
- [ ] Stage accepted.
