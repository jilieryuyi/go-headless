# Stage 1 — DOM Attribute Mutation

## Scope

Add a small, engine-owned attribute mutation surface to the existing lightweight `Element` handle. This increment deliberately does not introduce a full public Node tree or claim complete DOM compatibility.

## Implementation

- Added `Element.HasAttribute` for presence checks.
- Added `Element.SetAttribute` to create or replace an unnamespaced HTML attribute.
- Attribute names are validated, normalized to lower case, and matched case-insensitively.
- Added `Element.RemoveAttribute`; removing an absent or invalidly named attribute is a safe no-op.
- Attribute values are preserved in memory and escaped by the existing HTML serializer.
- Nil or uninitialized receivers are handled without panics; setting an attribute returns an error.

## Tests and file organization

- Added `document_test.go` beside `document.go` to keep tests for the DOM/document module together.
- Covered case-insensitive lookup and mutation, replacement, removal, invalid names, nil receivers, and serialized attribute output.
- Existing `page_test.go` remains focused on navigation and page integration.

## Changed files

- `document.go`
- `document_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/003-stage-1-dom-attributes.md`

## Verification

- Source and test changes were committed together on `main`.
- The GitHub Actions workflow runs `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Linux, macOS, and Windows.
- No local Go execution is claimed. The CI run triggered by this commit must be inspected before marking this increment verified.

## Next step

Continue Stage 1 with text-content replacement and element serialization semantics, using a separate colocated regression test increment. Keep selector and Node API expansion bounded by explicit acceptance tests.
