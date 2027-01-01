# Stage 943 — SharedArrayBuffer storage and access audit

**Status: source audit complete; implementation is gated on a safe storage-access abstraction. No SharedArrayBuffer API is exposed yet.**

## Source findings

- `js/typedarrays.go`: `arrayBufferObject` stores bytes directly in `data []byte`; detach state is a plain bool.
- `js/typedarrays.go`: TypedArray implementations are constructed over direct views of `buf.data`; element accessors use unsafe pointer arithmetic.
- `js/typedarrays.go`: `typedArrayObject._getIdx`, `_putIdx`, and index/property operations reach the typed-array accessors directly.
- `js/typedarrays.go`: DataView accessors and `arrayBufferObject.get/setUint*` read and write the same byte slice directly, including native-endian unsafe loads/stores.
- `js/builtin_typedarrays.go`: ArrayBuffer construction, slicing, and DataView creation assume ordinary ArrayBuffer storage and detachment semantics.
- `ArrayBuffer.Detach()` is explicitly documented as an owner-goroutine-only operation; the Runtime is not a concurrent shared-memory abstraction.

## Why a constructor-only implementation is unsafe

Sharing the same `[]byte` between Runtimes would permit unsynchronized Go reads/writes and fail the Go memory model. Adding a mutex only around the SharedArrayBuffer constructor would not protect TypedArray/DataView operations, which bypass such a lock through unsafe pointers. A lock around every access would also be insufficient if any exported slice or pointer can escape the protected region.

## Dependency-ordered implementation plan

- [x] Identify all storage and direct-access paths in TypedArray, DataView, ArrayBuffer and Go wrappers.
- [x] Record why sharing the existing byte slice or adding a constructor alone is not safe.
- [ ] Introduce a backing-store abstraction with explicit ordinary/shared modes and ownership/lifetime rules.
- [ ] Refactor all internal byte reads/writes and typed-array element operations to use safe backing-store accessors; retain the current fast path for non-shared ArrayBuffers where practical.
- [ ] Audit exported Go byte slices and pointer escape paths; shared storage must not expose unsynchronized mutable aliases.
- [ ] Add SharedArrayBuffer object/prototype/constructor semantics and cross-Runtime compatibility checks.
- [ ] Add focused tests for identity, byte length, cross-Runtime visibility, bounds, detach restrictions, and GC lifetime.
- [ ] Run Go tests, race tests, vet, and CI on Linux, Windows and macOS.

## Design constraints

1. Ordinary ArrayBuffer behavior and performance must remain unchanged unless tests prove otherwise.
2. SharedArrayBuffer must not be detached by the ArrayBuffer-only detach operation.
3. A shared backing store must remain alive while any Runtime object or typed-array view references it.
4. Cross-Runtime access must use a synchronization model compatible with the Go memory model.
5. Atomics will be implemented in a later stage on top of the same backing-store contract; do not imply that shared non-atomic operations provide stronger guarantees than ECMAScript specifies.
6. No unsafe pointer, mutable slice, or exported Go alias may bypass the shared access synchronization contract.

## Next step

Stage 944 should implement the backing-store abstraction and migrate the existing TypedArray/DataView access paths before adding the JavaScript-visible SharedArrayBuffer constructor. This ordering keeps the repository buildable and prevents a partially synchronized API from landing.

