# Stage 1 — Element Text Content and Serialization

## Scope

Extend the lightweight `Element` handle with a safe text-content replacement operation and standalone element serialization. This remains a deliberately limited DOM subset.

## Implementation

- Added `Element.SetTextContent`, which removes all existing children and inserts one text node when the supplied value is non-empty.
- Markup passed to `SetTextContent` is treated as text, not parsed as HTML; the serializer escapes it.
- Added `Element.HTML` to serialize the selected element and its descendants without serializing its parent.
- Invalid or nil element receivers return errors rather than panicking.

## Tests and file organization

- Extended `document_test.go` alongside `document.go`.
- Covered replacement of nested elements and comments, literal markup escaping, empty-value child removal, element serialization, and nil receivers.

## Changed files

- `document.go`
- `document_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/005-stage-1-dom-text-content.md`

## Verification

- CI baseline repair is committed in `004-ci-dependency-checksums.md`.
- This increment triggers the existing Linux, macOS, and Windows matrix after commit.
- Do not mark the increment verified until all jobs for its exact commit pass.

## Next step

Inspect the CI result, then continue with bounded selector semantics or a public node API. Avoid mixing selector expansion with unrelated mutation behavior in one increment.
