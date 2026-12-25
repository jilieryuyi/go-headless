# Stage 945b — Route DataView numeric access through backing-store methods

**Status: numeric ArrayBuffer accessors migrated to bounded copy access; TypedArray direct element/bulk access remains pending.**

## Changes

- Replaced uint8/16/32/64 numeric reads and writes with `readBytes`/`writeBytes` calls.
- Used `encoding/binary` for explicit little-/big-endian conversion, removing unsafe pointer loads/stores from the numeric accessor block.
- Routed signed integer and BigInt accessors through the same numeric primitives.
- Added focused shared-store tests for 8-, 16-, 32- and 64-bit access and both endian modes in the existing `js/typedarrays_test.go`.

## Safety boundary

This only closes the numeric DataView/ArrayBuffer accessor path. TypedArray element methods still operate on direct slice views and unsafe pointers; DataView export and built-in bulk operations still contain direct slice access. No JavaScript-visible SharedArrayBuffer is enabled.


## Stage 945c — Shared TypedArray indexed access

Shared-store TypedArray indexed property reads and writes now use the ArrayBuffer numeric accessors, with native-endian encoding and the existing TypedArray conversion routines. Ordinary ArrayBuffers retain the original typed-slice fast path. The typed-slice implementation still contains unsafe element access and remains in use by non-indexed algorithms such as sorting/swapping and bulk operations; exports also remain direct aliases. This is not full TypedArray shared-memory support.


## Stage 945d — Shared TypedArray swaps

Shared-store TypedArray sort/reverse swap sites now exchange element bytes through bounded backing-store copies rather than typed-slice unsafe pointers. Element width is bounded by the existing TypedArray element sizes (up to eight bytes), and the test verifies that a non-zero view offset is respected. This does not yet make sort safe overall: its default Less comparison still calls the unsafe typed-slice comparator, and the bulk-operation and export paths remain outstanding.


## Stage 945e — Shared TypedArray sort comparisons

The shared-storage sort path now obtains both custom-comparator arguments and default comparison operands through getSharedElement. Default ordering handles integer-like values, floating-point NaN ordering, and BigInt comparison without calling the unsafe typed-slice Less implementation. Ordinary ArrayBuffers retain their existing optimized path. Bulk operations and exports remain unaudited/migrated.
