# Stage 2088 — Correct large gradian remainder expectations

Date: 2026-12-23  
Branch: `main`  
Module: Raster CSS hue normalization  
Status: Test correction committed; user-local verification pending.

## Failure analysis

The full-suite report exposed two failures in the Stage 2086 regression tests. The production implementation correctly computes the floating-point remainder of the parsed finite CSS number in its original unit before converting gradians to degrees. For the actual IEEE-754 float64 value represented by `1e308`, `math.Mod(1e308, 400)` is not zero; multiplying that remainder by `0.9` yields approximately `302.4` degrees.

The previous expected value of zero incorrectly assumed exact decimal divisibility at a magnitude where float64 cannot preserve the decimal remainder. The conversion implementation was therefore not changed.

## Changes

- Corrected the large-gradian unit test to derive its expected value from `math.Mod(1e308, 400) * 0.9`.
- Corrected LCH and OKLCH equivalence expectations to use `302.4deg`.
- Kept all tests in `raster_test.go`; no new test file.

## Validation

Awaiting user-local execution:

```powershell
git pull --ff-only origin main
go test . -run '^(TestParseRasterHueLargeFiniteUnits|TestParseRasterPerceptualColorsAcceptLargeFiniteHueUnits)$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored.
