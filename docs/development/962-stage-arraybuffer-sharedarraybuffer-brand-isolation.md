# Stage 962 — ArrayBuffer / SharedArrayBuffer cross-brand isolation

## Implemented

- [x] `ArrayBuffer.prototype.byteLength` now requires an ordinary ArrayBuffer backing store and rejects SharedArrayBuffer.
- [x] `ArrayBuffer.prototype.slice` now requires an ordinary ArrayBuffer backing store and rejects SharedArrayBuffer.
- [x] ArrayBuffer slice validates that the Species result is also an ordinary ArrayBuffer, rejecting SharedArrayBuffer results.
- [x] Extend `TestSharedArrayBufferPublicConstructorAndAtomicsBrand` in the existing `js/builtin_typedarrays_test.go` to cover cross-brand getter/method borrowing in both directions.
- [x] Verify ArrayBuffer slice rejects a SharedArrayBuffer returned by a custom Species constructor.
- [x] Verify SharedArrayBuffer slice rejects an ordinary ArrayBuffer returned by a custom Species constructor.

Regression test commit: `3f8ae4d93211060b73c43161fdbbeb61331e6716`.

## Validation pending

- [ ] Focused TypedArray/ArrayBuffer tests.
- [ ] Full Go test suite.
- [ ] Race detector and vet.
- [ ] Exact-head GitHub Actions matrix.

## Rationale

The runtime uses a common internal `arrayBufferObject` representation for ordinary and shared buffers. Public built-in methods must therefore check the shared-store brand in addition to the Go implementation type. Without these checks, an ordinary ArrayBuffer getter or slice method could accept a SharedArrayBuffer receiver, violating the ECMAScript brand boundary.
