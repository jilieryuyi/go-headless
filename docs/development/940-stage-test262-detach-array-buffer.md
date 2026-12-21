# Stage 940 — Implement Test262 $262.detachArrayBuffer

**Status: implementation and regression tests committed; exact-head CI pending.**

- [x] Reuse the engine's existing `ArrayBuffer.Detach()` primitive rather than duplicating detach state transitions.
- [x] Install `$262.detachArrayBuffer(buffer)` on each Test262 host object.
- [x] Reject missing arguments and non-ArrayBuffer values with TypeError.
- [x] Verify detachment is observable through ArrayBuffer and TypedArray view lengths.
- [x] Verify repeated detachment remains harmless.
- [x] Keep regression tests in the existing `js/test262_host_test.go`.
- [x] Update the Stage 939 host API inventory.
- [ ] Run focused host tests, full Go tests, vet, and exact-head CI on Linux, Windows, and macOS.

Implementation: `cc5a85815a64f33b6c74c189e483ce7929b7f61a`.
Tests: `19cb7f81d7d4999e82848e9c6e9fcbbb2e0fef74`.
Fixture correction: `0ac9326dbe8a2c9f182002689b3b5b2fea005fc3`.
Inventory update: `3e133dbaca3815d44f76c8dc9abbcad09e4f36a1`.
