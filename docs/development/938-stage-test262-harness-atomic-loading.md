# Stage 938 — Make Test262 harness include loading atomic

**Status: regression test committed; exact-head CI pending.**

- [x] Exercise a multi-include request where the first source exists and a later source is missing.
- [x] Verify the loader returns a contextual error naming the missing resource.
- [x] Verify no partially populated include map escapes on failure.
- [x] Keep the regression test in the existing `js/test262_harness_test.go`.
- [ ] Run focused harness tests, full tests, vet, and exact-head cross-platform CI.

Test commit: 38c13a262cb873cdaa7bf837b16c4e41f2f110fd.
