# Stage 2049 — CSS color() extended-range channel and alpha handling

**Date:** 2026-12-23  
**Branch:** `main`  
**Status:** Implemented; awaiting user-local validation.

## Problem

The Stage 2047 equivalence regression revealed that `parseRasterColorFunction` rejected finite negative channels, values above one in non-XYZ spaces, and out-of-range alpha. This contradicted the extended-range cases the tests were intended to cover.

## Changes

- Accept finite extended-range channel values for all supported `color()` spaces.
- Apply signed transfer behavior for negative Adobe RGB channels and retain linear branches for negative sRGB, Display P3, ProPhoto RGB, and Rec.2020 values.
- Clip converted output channels through a single sRGB byte conversion helper instead of allowing out-of-range float-to-byte wraparound.
- Parse modern `color()` alpha separately from legacy RGB alpha and clamp finite numeric or percentage values to [0, 1].
- Keep legacy `rgb()`/other function alpha validation unchanged.
- Keep tests grouped in `raster_test.go`; no new test file.

## Validation

The user-reported full-suite run before this fix failed in 18 Stage 2047 subtests. The parser correction has not yet been validated by a subsequent local run. Please run:

```powershell
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.


## Legacy test expectation reconciliation

The later full-suite run exposed stale rejection assertions from before extended-range CSS `color()` support. Finite negative/above-one channels and out-of-range alpha are now valid inputs and are clipped during conversion/output. Updated the older tests to reject malformed syntax and non-finite values only, and added a focused acceptance regression test spanning the supported color spaces. Validation remains pending.
