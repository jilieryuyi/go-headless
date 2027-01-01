# Stage 945 — Shared DataView numeric access and endianness

**Status: colocated regression test committed; focused/full tests, race, vet, and exact-head CI pending.**

- [x] Exercise JavaScript DataView getters and setters over a shared backing store.
- [x] Cover a non-zero DataView byte offset and both big-endian and little-endian 32-bit access.
- [x] Verify byte-level observations agree with the numeric values and endianness.\n- [x] Verify DataView writes are visible through an aliased Uint8Array and Uint8Array writes are visible through DataView reads on the same shared backing store.
- [x] Keep the regression in `js/typedarrays_test.go`; no additional test file.
- [ ] Run focused DataView tests, full CGO-disabled tests, race detector, and vet.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; fix failures and continue.
- [ ] Continue auditing shared DataView and TypedArray methods for any path bypassing `readBytes`/`writeBytes` before exposing SharedArrayBuffer publicly.

This stage verifies shared backing-store routing and DataView byte-order behavior. It does not claim Atomics semantics or SharedArrayBuffer public-constructor conformance.

Test commit: `0f91625897d2c3e4a022c337ea6fe4a97b45d7db`.
