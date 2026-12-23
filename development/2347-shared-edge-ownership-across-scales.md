# Stage 2347 — Verify shared-edge ownership for both square diagonals across scales (2026-12-24)

## Goal

Extend shared-edge top-left tests beyond one diagonal and one coordinate frame.

## Coverage

- Test both diagonal tessellations of a square.
- Check endpoints and a deterministic set of interior samples on each shared diagonal.
- Repeat at fractional and large translations and at small and large scales.
- Keep tests in the existing `raster_test.go`.

## Status

- [x] Stage 2346 full-suite validation accepted from user feedback.
- [x] Add both-diagonal shared-edge ownership regression coverage.
- [x] Direct main; CI ignored.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
