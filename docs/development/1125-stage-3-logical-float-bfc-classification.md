# Stage 1125 — Logical float keywords in BFC classification

## Scope

Extend the Stage 1124 BFC predicate to recognize the CSS flow-relative float keywords `inline-start` and `inline-end`. The predicate continues to classify formatting-context boundaries only; it does not position floats or implement clearance.

## Changes

- `layout.go`: classify `left`, `right`, `inline-start`, and `inline-end` as float BFC roots. Keyword matching is case-insensitive and trims surrounding whitespace.
- `layout_test.go`: extend the existing float/clear table-driven test with both logical keywords and a normalization case. No new test file.

## Status

**Implementation committed; local execution and exact-head CI validation pending.**

## Verification commands

```sh
go test . -run '^TestLayoutFloatAndClearFormattingContextBoundaries$' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

## Limitations

Float placement, inline wrapping around floats, writing-mode-dependent physical side resolution, and clearance placement remain unsupported. Recognizing a float keyword as a BFC root must not be interpreted as implementing those behaviors.
