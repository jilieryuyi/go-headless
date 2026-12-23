# Stage 1949 — CSS viewport range signed-zero and subnormal boundaries

**Date:** 2026-12-23  
**Status:** Implemented; awaiting local validation  
**Branch:** `main`

## Scope

Extend CSS viewport range-length regression coverage around signed zero and negative subnormal values. No production implementation changes are included.

## Coverage

The new `TestCSSViewportRangeLengthSignedZeroAndSubnormal` test in `page_pipeline_test.go` covers:

- Negative zero and positive zero parsing.
- Preservation of the negative-zero sign bit at the range parser boundary.
- Negative subnormal values that remain representable.
- Rejection of non-zero values that underflow during parsing.
- Rejection of malformed repeated signs.
- Strict and inclusive viewport comparisons against negative subnormal and negative-zero bounds.
- Consistency across syntax validation, feature matching, and stylesheet media application.

All cases are grouped in the existing test file; no new test file is created.

## Validation

Stage 1948 is marked locally verified based on the user's report that `go test ./... -count=1 -v -timeout 300s` passed. Stage 1949 awaits local validation. No Go tests were run during remote editing.

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportRangeLengthSignedZeroAndSubnormal$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
