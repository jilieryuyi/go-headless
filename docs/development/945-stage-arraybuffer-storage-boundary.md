# Stage 945b — Route DataView numeric access through backing-store methods

**Status: numeric ArrayBuffer accessors migrated to bounded copy access; TypedArray direct element/bulk access remains pending.**

## Changes

- Replaced uint8/16/32/64 numeric reads and writes with `readBytes`/`writeBytes` calls.
- Used `encoding/binary` for explicit little-/big-endian conversion, removing unsafe pointer loads/stores from the numeric accessor block.
- Routed signed integer and BigInt accessors through the same numeric primitives.
- Added focused shared-store tests for 8-, 16-, 32- and 64-bit access and both endian modes in the existing `js/typedarrays_test.go`.

## Safety boundary

This only closes the numeric DataView/ArrayBuffer accessor path. TypedArray element methods still operate on direct slice views and unsafe pointers; DataView export and built-in bulk operations still contain direct slice access. No JavaScript-visible SharedArrayBuffer is enabled.
