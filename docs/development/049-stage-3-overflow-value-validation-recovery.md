# Stage 049 — Overflow value validation and declaration recovery

## Goal

Reject invalid `overflow`, `overflow-x`, and `overflow-y` values before shorthand expansion so malformed declarations cannot leak into computed style or affect BFC decisions.

## Implementation

Added `validCSSPropertyValue` in `css.go` and integrated it into `parseCSSDeclarations`.

- The `overflow` shorthand accepts one or two supported overflow keywords.
- The axis longhands accept exactly one supported keyword.
- Supported values are `visible`, `hidden`, `clip`, `scroll`, and `auto`, plus CSS-wide `inherit`, `initial`, and `unset` when used as a single value.
- CSS-wide keywords cannot be combined as the two values of the shorthand.
- Keyword matching is case-insensitive.
- Invalid declarations are discarded before shorthand expansion, preserving earlier valid declarations in the declaration block.

The generic declaration parser's existing comment stripping, token splitting, and balanced-component checks remain in place.

## Regression coverage

Added `TestLayoutOverflowInvalidDeclarationRecovery` to `layout_test.go`.

It covers unknown values, invalid shorthand arity, preserving earlier valid shorthand and axis declarations, later valid declaration recovery, uppercase keywords, comments/whitespace, and invalid multi-value axis longhands. Assertions use layout geometry to verify BFC establishment versus parent/child margin collapse.

All layout regression cases remain consolidated in `layout_test.go`.

## Files

- `css.go`
- `layout_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head CI passes on Ubuntu, macOS, and Windows.

No local Go test or vet execution is claimed.
