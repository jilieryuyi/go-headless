# Stage 941 — Implement Test262 $262.gc

**Status: implementation and colocated regression test committed; exact-head CI pending.**

- [x] Install `$262.gc()` on each Test262 host object.
- [x] Delegate collection to Go's `runtime.GC()` rather than introducing a fake JavaScript-level collector.
- [x] Return JavaScript `undefined` and keep the host method zero-arity.
- [x] Verify the method exists, can be invoked repeatedly, and returns `undefined`.
- [x] Keep regression coverage in the existing `js/test262_host_test.go`.
- [x] Update the Stage 939 host API inventory.
- [ ] Run focused host tests, full Go tests, vet, and exact-head CI on Linux, Windows, and macOS; repair failures while continuing development.
