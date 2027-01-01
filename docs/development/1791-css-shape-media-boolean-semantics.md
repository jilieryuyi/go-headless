# Stage 1791 — CSS shape media-feature boolean semantics

## Scope

Correct boolean-context evaluation for the discrete CSS `shape` media feature.

## Behavior

The CSS Round Display specification defines `shape` as a discrete feature with values `rect` and `round`, and identifies `rect` as its initial value. The renderer uses a rectangular output surface. A bare discrete media feature matches only when its value differs from the initial value, so `(shape)` is false for this renderer; `not (shape)` is true. Explicit comparisons remain unchanged: `(shape: rect)` matches and `(shape: round)` does not.

## Changes

- Updated the existing media-feature evaluator to return false for bare `shape` boolean context.
- Extended the existing `TestCSSViewportShapeMediaFeature` regression table and stylesheet negation cases in `page_pipeline_test.go`.
- No new test file.

## Verification

Awaiting user-local verification:

```powershell
go test . -run '^TestCSSViewportShapeMediaFeature$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

All changes are committed directly to `main`. CI results are ignored.

## Reference

- https://drafts.csswg.org/css-round-display/#the-shape-media-feature