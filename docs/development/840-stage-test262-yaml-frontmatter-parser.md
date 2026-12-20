# Stage 840 — Parse Test262 frontmatter with a YAML parser

**Status: implementation and regression tests committed; local execution and exact-head CI verification pending**

## Goal

Make the Test262 metadata reader accept valid YAML frontmatter rather than a hand-written YAML-like subset. The metadata API must continue to consume only the fields needed for capability filtering and preserve the JavaScript source body exactly.

## Work items

- [x] Reuse the repository's already-pinned `gopkg.in/yaml.v2` dependency as a direct dependency.
- [x] Decode description, features, flags, includes, and negative phase/type through typed YAML fields.
- [x] Preserve forward compatibility by ignoring unrelated YAML metadata fields.
- [x] Cover quoted commas in flow sequences, block scalar descriptions, inline negative mappings, comments, and invalid field types.
- [x] Keep implementation and tests together in `js/`.
- [ ] Run focused metadata tests, all `js/... ` tests, `CGO_ENABLED=0 go test ./...`, race tests, and vet.
- [ ] Record exact-head Actions results; CI remains non-blocking.

## Design constraints

- This is a metadata parser, not a Test262 execution harness.
- Do not mark any upstream Test262 test as passing based on metadata parsing.
- Keep unknown metadata fields forward-compatible.
- Continue rejecting missing frontmatter, malformed YAML, and incomplete negative metadata.
- Preserve the pinned Test262 revision and upstream source/license requirements.

## Changed files

- `js/test262_metadata.go`
- `js/test262_metadata_test.go`
- `js/test262/README.md`
- `go.mod`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

- Source-level review completed against the pinned Test262 integration notes.
- Local Go tests and vet were not available through the GitHub file-editing path in this run; exact-head CI is pending.
