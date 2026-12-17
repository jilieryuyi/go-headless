# Stage 046 — Overflow shorthand cascade and computed axes

## Goal

Make BFC detection depend on the final cascaded `overflow-x` and `overflow-y` values. A shorthand declaration must not continue to trigger BFC after both longhands override it.

## Implementation

- Expand one-value and two-value `overflow` shorthand into both axis longhands during CSS declaration parsing. The generated longhands participate in the same cascade, selector specificity, source order, and `!important` handling as explicit declarations.
- Keep BFC detection based on the final axis values, not the raw shorthand property.
- Apply the cross-axis computed-value rules: when one axis is neither `visible` nor `clip`, a `visible` value on the other axis computes to `auto`, and `clip` computes to `hidden`.
- Retain `display: flow-root` as an independent BFC trigger.

## Regression coverage

Added `TestLayoutOverflowShorthandAndLonghandCascadeControlsBFC` to `layout_test.go`. It checks:

- Both longhands overriding an earlier hidden shorthand.
- A single longhand override leaving the other hidden axis effective.
- A later shorthand resetting an earlier longhand.
- Important shorthand declarations resisting normal longhands.
- Important longhands overriding a normal shorthand.
- Clip/visible combinations that do not establish a BFC.
- Clip paired with auto and visible paired with scroll, which establish a BFC after computed-value normalization.
- Two-value shorthand forms `clip auto`, `clip visible`, and `hidden visible`.

Every case verifies parent and child geometry to distinguish margin collapse from BFC containment.

## Files

- `css.go`
- `layout.go`
- `layout_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

All tests for the layout module remain in `layout_test.go`.

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head CI passes on Ubuntu, macOS, and Windows.

No local Go test or vet execution is claimed.
