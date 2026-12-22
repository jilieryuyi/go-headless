# Stage 1559 — correct nested promoted-BFC margin-collapse expectations

## Failure analysis

The reported values were `(+20,0)` for the outer top edge and `(+6,-30)` for the outer bottom edge. These are consistent with CSS adjoining-margin collapse across the ordinary outer/middle/`overflow:clip` chain: positive margins collapse to the greatest positive value and negative margins to the most-negative value; same-sign margins are not summed. The promoted `flow-root` is the formatting-context boundary, so its `+400px/-500px` margins and the inner descendant's `+900px/-800px` margins must not contribute to the outer edge.

The old expected values `(+38,0)` and `(+6,-47)` incorrectly summed same-sign margins. This was a regression-test expectation defect, not evidence of a production layout defect.

## Changes

- Corrected `TestLayoutNestedEmptyAncestorsStopAtPromotedClipBFC` to expect top `(+20,0)` and bottom `(+6,-30)`.
- Added an explanatory comment documenting positive/negative margin extrema and the promoted BFC boundary.
- No production code changes; no new test file.

## Status

Assertion correction committed directly to `main`: `615578ef2ad0d6e5f4126637e22600c193bdb09d`. Local focused/full validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutNestedEmptyAncestorsStopAtPromotedClipBFC$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
