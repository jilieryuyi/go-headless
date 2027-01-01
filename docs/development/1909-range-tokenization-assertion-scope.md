# Stage 1909 — Scope escaped range tokenization assertion correctly

**Status: test correction committed; local verification pending.**

## Reported failure

The user reported that `TestCSSViewportRangeChainOperatorValidation` failed with:

```
escaped range tokenization = []string{"min-width:", "40p\\78"}, want five tokens with width in the feature position
```

## Root cause

The diagnostic assertion was guarded only by the presence of `40p\\78`. That also matched colon-form feature cases such as `(min-width: 40p\\78)`, whose correct tokenization has two fields and is not a five-token range chain. The implementation was not expected to turn a colon-form feature into range syntax.

## Change

Narrowed the assertion guard to escaped values in range syntax (the feature body contains `40p\\78` and no colon). The existing dimension decoder and range-length assertions remain in place. No new test file was added.

## Verification

```powershell
git pull origin main
go test . -run '^TestCSSViewportRangeChainOperatorValidation$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI is ignored. Do not mark this stage complete until local test output is reported successful.
