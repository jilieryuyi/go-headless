# Engine extraction Stage 0003 — move CSS numeric primitive

**Date:** 2027-01-02  
**Branch:** `main`  
**Status:** IMPLEMENTED; focused local validation pending.

## Delivered

- Added `css.CSSNumber` as the first behavior-bearing CSS API in the independent package.
- Moved the numeric parsing implementation to `css/number.go`, preserving the existing CSS whitespace set and `strconv.ParseFloat` behavior.
- Kept the root `goheadless.CSSNumber` API as a compatibility wrapper delegating to the engine package.
- Added parity coverage to the existing root `css_test.go`; no new test file.
- The `css` package has no dependency on the root browser package.

## Next local commands

```bash
gofmt -w css/number.go css.go css_test.go
go test -p 1 . -run '^TestCSSNumberDelegatesToIndependentEngine$' -count=1 -v -timeout=180s
go test -p 1 ./css
```

Ignore CI results. The stage remains pending until the user-provided local log confirms the focused test actually ran against this source commit.
