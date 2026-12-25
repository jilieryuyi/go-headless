# Stage 2090 — Chromatic reference samples across RGB color spaces

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS Color 4 conversion  
Status: Regression coverage committed; user-local verification pending.

## Goal

Add mixed-channel reference samples that exercise RGB transfer decoding, matrix conversion, cross-channel influence, and final sRGB gamut clipping. Neutral-axis tests alone cannot detect all matrix coefficient or channel-mixing errors.

## Changes

- Added `TestParseRasterRGBColorSpacesChromaticReferenceSamples` to the existing `raster_test.go`.
- Cover sRGB, linear sRGB, Display P3, A98 RGB, ProPhoto RGB, and Rec. 2020.
- Use mixed and warm chromatic samples for wide-gamut spaces, including cases that clip one or more output channels.
- Keep the test grouped in `raster_test.go`; no new test file and no production change.
- Mark Stages 2086–2089 locally validated based on the user's report that the full `go test ./... -count=1 -v -timeout 300s` command passed.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^TestParseRasterRGBColorSpacesChromaticReferenceSamples$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
