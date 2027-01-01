# Stage 1947 — CSS viewport length dimension-token rejection boundaries

**Date:** 2026-12-23  
**Status:** Implemented; awaiting local validation  
**Branch:** `main`

## Scope

Add negative and positive regression coverage for CSS length dimension token parsing in viewport media range expressions. This stage is test-only and does not change production parsing behavior.

## Coverage

The new `TestCSSViewportLengthDimensionTokenBoundaries` test in the existing `page_pipeline_test.go` covers:

- A valid escaped `px` unit.
- Invalid identifier suffixes and trailing digits/punctuation.
- Missing units and unknown units.
- Incomplete exponents and malformed numeric significands.
- An escaped unit followed by identifier characters.

Each case checks syntax availability, viewport feature matching, and stylesheet media application to ensure malformed dimensions are rejected consistently.

## Validation

Stages 1945 and 1946 are marked locally verified based on the user's report that the full Go test suite passed. Stage 1947 itself awaits local validation; no Go tests were run during remote editing.

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportLengthDimensionTokenBoundaries$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
