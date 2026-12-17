# Stage 047 — Overflow keywords and BFC participation boundaries

## Goal

Verify that overflow CSS-wide keywords and non-participating `display:none` descendants interact correctly with the block formatting context and margin-collapse implementation.

## Findings and implementation

The Stage 046 cascade expands the overflow shorthand into both axis properties. The computed-style layer already resolves `inherit` by looking up the parent's corresponding computed property and resolves `initial` by removing the explicit value. The layout BFC predicate treats absent axis values as the initial `visible` value. No additional production-code change was necessary for these keyword cases.

The layout child traversal already skips `display:none` elements. Regression coverage now protects that behavior where the hidden element has overflow styling that would otherwise establish a BFC.

The existing `display: flow-root` BFC trigger remains independent of overflow values, including `overflow: clip`.

## Regression coverage

Added `TestLayoutOverflowKeywordsAndDisplayNoneBFCBoundaries` to `layout_test.go`. It verifies:

- `overflow: initial` resets the axes to their initial visible behavior and allows parent/child margin collapse.
- `overflow: inherit` uses the parent's hidden overflow axes and establishes a BFC.
- `display: flow-root` still establishes a BFC when overflow is clip.
- A `display:none` child with `overflow:hidden` is omitted from in-flow child traversal and does not interrupt the actual child's margin collapse.

The assertions use layout geometry and parent content height rather than only checking style-map values.

## Files

- `layout_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

No production-code change was needed in this stage. Layout module tests remain consolidated in `layout_test.go`.

## Verification

- [ ] `CGO_ENABLED=0 go test ./...`
- [ ] `CGO_ENABLED=0 go vet ./...`
- [ ] Exact-head CI passes on Ubuntu, macOS, and Windows.

No local Go test or vet execution is claimed.
