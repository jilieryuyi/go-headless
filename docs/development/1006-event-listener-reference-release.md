# Stage 1006 follow-up — Event listener reference release

## Goal

Ensure removing an EventTarget listener releases references held by the listener slice, not merely hiding the entry by reducing the slice length.

## Finding

The removal path previously used an append-based slice deletion. Although the visible slice became shorter, the old final element remained in the backing array. That stale entry could retain the callback, AbortSignal, and abort callback for the lifetime of the backing array.

## Changes

- Compact the listener slice in place.
- Zero the old tail slot before reslicing.
- Delete the event-type bucket when its final listener is removed, and delete the target map when no event types remain.
- Keep regression coverage in the existing page_pipeline_test.go; no new test file.

## Verification

- [x] Verify first, middle, and final listener removal preserve remaining-listener order.
- [x] Verify each removed tail slot clears callback, signal, and abort callback references.
- [x] Verify the empty per-target listener map is deleted after final removal.
- [ ] Run focused event tests (expanded removal-position coverage).
- [ ] Run CGO_ENABLED=0 go test ./....
- [ ] Run go test -race ./....
- [ ] Run CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head GitHub Actions on Ubuntu, macOS, and Windows. Queued runs are pending, not passing.

## Compatibility boundary

This is a memory-retention fix only. It does not expand EventTarget or DOM event standards coverage.
