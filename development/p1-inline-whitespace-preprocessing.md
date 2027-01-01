# P1 inline whitespace preprocessing

## Scope

This increment adds `FormatTextRuns`, a deterministic preprocessing step over
the text runs produced by `Document.TextRuns()`:

- `normal` and `nowrap` collapse CSS ASCII whitespace sequences to one space,
  including sequences spanning adjacent DOM text runs and style boundaries.
- `pre-line` collapses spaces/tabs but retains segment breaks as hard-break items.
- `pre`, `pre-wrap`, and `break-spaces` preserve spaces/tabs and convert CR,
  LF, CRLF, and form-feed segment breaks to hard-break items.
- `nowrap` and `pre` mark items as not permitting soft wrapping; other modeled
  modes permit the later line breaker to consider soft wraps.
- Non-breaking space is not treated as collapsible CSS whitespace.
- Emitted content retains the style of its source run. A collapsed whitespace
  sequence spanning style boundaries uses the style of its first whitespace
  character.

## Deliberate limitations

This is not a complete CSS Text implementation. It does not trim line-edge
spaces, implement tab stops, hyphenation, language-sensitive line-break
opportunities, text-transform, shaping, glyph measurement, or line boxes.
Whitespace processing is a bounded foundation for the inline formatter, not a
claim of standards-complete rendering.

## Validation

Tests cover cross-run collapsing, preserved spaces and CR/LF/FF breaks,
pre-line behavior, nowrap wrapping policy, NBSP preservation, and empty input.
Tests have not been executed in this GitHub editing session; local validation
remains pending:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

## Next increment

Add a measurable line-layout contract: a font metrics/shaping interface that
returns advances and break opportunities, plus line-height resolution and
line-box records. Do not use a rune-count width approximation.


## Follow-up status

`FormatTextRuns()` is now implemented in `inline_text.go`. Regression coverage includes cross-run whitespace collapsing, explicit `<br>` breaks, preserved whitespace and CR/LF/FF hard breaks, `pre-line`, `nowrap`, `pre`, unknown-mode fallback, and NBSP preservation. This remains preprocessing only: no glyph metrics, line breaking, or line boxes are produced. Local validation is still pending.
