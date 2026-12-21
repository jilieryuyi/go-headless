# Stage 945a — Introduce an ArrayBuffer backing-store access boundary

**Status: access abstraction and focused unit tests added; existing TypedArray/DataView hot paths are not migrated yet.**

## Changes

- Added an optional `sharedData *sharedByteStore` field to `arrayBufferObject`.
- Added `byteLength`, `readBytes`, and `writeBytes` methods. Ordinary buffers continue to use their existing `[]byte` storage; shared storage delegates to the synchronized copy-based primitive.
- Added tests for ordinary and shared storage, bounded reads/writes, and invalid offsets/ranges in the existing `js/typedarrays_test.go`.

## Safety boundary

This step establishes the object-level abstraction but does not connect any JavaScript-visible object to shared storage. TypedArray constructors still create direct slice views, element access still uses unsafe pointer arithmetic, DataView and built-in copy/slice paths still access `data` directly, and Go wrapper/export paths can expose mutable slices. The abstraction must not be mistaken for complete shared-memory support.

## Next

Migrate DataView accessors, then TypedArray element and bulk operations, and audit every remaining direct `data` access and Go alias escape before any SharedArrayBuffer constructor is exposed.
