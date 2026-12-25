# Stage 1907 — Decode standalone escaped dimension units

**Status: production fix committed; local verification pending.**

## Failure

The user reported that the full Go test run failed only in `TestCSSViewportRangeChainOperatorValidation`:

```
cssViewportDecodeDimensionUnit("p\\78") = "p\\78", want px
```

## Root cause

`cssViewportDecodeDimensionUnit` assumed every input contained a numeric dimension prefix. For a standalone unit identifier, `cssViewportDimensionNumberEnd` returns zero and the function returned the original token before attempting CSS identifier decoding.

## Fix

- Treat the numeric prefix as optional.
- Decode the entire input when it is a standalone escaped unit identifier.
- Preserve the existing behavior for complete dimensions such as `40p\\78`.
- Keep the shared decoder's synthetic trailing whitespace so terminal hexadecimal escapes are decoded correctly.

The existing stage-isolation assertion in `TestCSSViewportRangeChainOperatorValidation` covers the standalone unit, full dimension parsing, and escaped range tokenization. No new test file is needed.

## Verification

```powershell
git pull origin main
go test . -run '^TestCSSViewportRangeChainOperatorValidation$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI is ignored per project instructions. Do not mark this stage complete until local test output confirms it.
