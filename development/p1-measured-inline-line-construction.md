# P1 measured inline line construction

## Scope

`BuildTextLines(items, maxWidth, shaper)` now consumes normalized inline text
and a caller-provided `TextShaper`:

- Shapes each content item and validates exact cluster coverage and finite,
  non-negative advances and font metrics.
- Accumulates measured CSS-pixel advances and wraps only at
  backend-provided `BreakAfter` opportunities.
- Honors `AllowSoftWrap=false` without discarding an earlier legal break before
  an unwrappable segment.
- Treats explicit hard breaks as line terminators, including leading,
  consecutive, and terminal breaks.
- Emits line Y positions, widths, heights, baselines, and positioned fragments.
- Merges adjacent fragments with identical computed text styles.

An unbreakable segment wider than the available width is allowed to overflow.
Hard-break-only empty lines obtain their metrics by shaping an empty string
with the break's computed style.

## Limitations

This is a bounded greedy line builder, not a complete CSS inline formatting
context. It does not implement line-edge whitespace trimming, justification,
text alignment, bidi visual reordering, vertical-align, inline replaced
elements, floats, hyphenation, language-specific break generation, or font
fallback itself. A concrete font backend is still required; the repository
does not yet provide one. The resulting line fragments are not yet connected
to block layout, display-list text commands, rasterization, or screenshots.

## Validation

Regression tests cover measured wrapping, nowrap overflow, wrapping before a
nowrap segment at a preceding opportunity, hard-break empty/trailing lines,
fragment merging, invalid widths, and shaper errors. Tests have not been run
in this GitHub editing session; local validation remains pending:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

## Next increment

Integrate the line builder into block layout using each block's content width,
then connect line fragments to the display-list model. Keep text paint/raster
work separate from this geometry step.
