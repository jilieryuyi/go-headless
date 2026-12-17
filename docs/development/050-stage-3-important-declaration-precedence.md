# Stage 050 — Important declaration parsing and block precedence

## Goal

Make CSS declaration-block parsing respect the priority of `!important` declarations and recognize the permitted whitespace around the annotation, including whitespace introduced by comments.

## Implementation

Updated `parseCSSDeclarations` in `css.go`.

- Added `findCSSImportantSuffix`, which locates a trailing top-level `!` annotation while ignoring escaped characters, quoted strings, and nested component values.
- The annotation accepts CSS whitespace between `!` and `important`; comments have already been converted to whitespace by the existing comment stripper.
- Added `setCSSDeclaration` so a later normal declaration cannot replace an earlier important declaration in the same declaration block.
- Later important declarations still replace earlier important declarations.
- Importance is retained independently for expanded shorthand axes and longhand declarations.

## Regression coverage

Added `TestLayoutOverflowImportantDeclarationBlockPrecedence` to `layout_test.go`.

Cases cover earlier important versus later normal declarations, important visible values, whitespace-separated annotations, comment-separated annotations, later important declarations, and important longhand/shorthand interactions.

Assertions use layout positions and content heights to verify the resulting BFC and margin-collapse behavior. Layout tests remain consolidated in `layout_test.go`.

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
