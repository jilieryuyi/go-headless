# Stage 1126 — Independent formatting-context display modes

## Scope

Extend the existing formatting-context boundary predicate so margin propagation does not cross display modes that establish an independent formatting context.

## Changes

- `layout.go`: recognize `flow-root`, `inline-block`, `table`, `inline-table`, `table-cell`, `table-caption`, `flex`, `inline-flex`, `grid`, and `inline-grid`.
- `layout_test.go`: add positive and negative cases to the existing `TestLayoutFloatAndClearFormattingContextBoundaries` table. No new test file.
- `docs/development/000-development-plan.md` and `docs/roadmap.md`: record the stage and remaining limitations.

## Status

**Implementation committed; focused/full test execution pending.**

## Verification commands

```sh
go test . -run '^TestLayoutFloatAndClearFormattingContextBoundaries$' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

## Limitations

This stage changes formatting-context classification only. It does not implement inline formatting, table layout, Flexbox, or Grid algorithms.
