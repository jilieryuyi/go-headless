# Stage 1908 — Decode terminal escaped units directly

**Status: revised production fix committed; local verification pending.**

## Repeated failure

The user reran the full test suite after Stage 1907 and reported the same failure:

```
cssViewportDecodeDimensionUnit("p\\78") = "p\\78", want px
```

This demonstrates that Stage 1907's optional numeric-prefix change was insufficient. Do not mark Stage 1907 as verified or resolved.

## Revised implementation

The dimension-unit helper now passes the original escaped unit token directly to `decodeCSSIdentifier`, without appending synthetic whitespace. The shared decoder already consumes a terminal hexadecimal escape at end-of-input. This avoids introducing a synthetic character into the identifier token while retaining the optional numeric prefix support.

## Verification

```powershell
git pull origin main
go test . -run '^TestCSSViewportRangeChainOperatorValidation$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI is ignored. Mark this stage complete only after the user reports successful local tests.
