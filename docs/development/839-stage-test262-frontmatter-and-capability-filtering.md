# Stage 839 — Test262 frontmatter metadata and capability filtering

**Status: metadata parser, capability classifier, and regression tests committed; execution pending**

## Goal

Parse the YAML frontmatter used by official Test262 tests and classify tests before execution. Keep metadata interpretation separate from JavaScript execution so unsupported features, flags, includes, and negative phases are explicit rather than false passes.

## Work items

- [x] Confirm Test262 frontmatter delimiters and common metadata fields.
- [x] Add typed metadata structures for description, flags, includes, features, and negative phase/type.
- [x] Parse frontmatter without executing test source.
- [x] Add a capability classifier with explicit supported feature/flag/include sets and stable skip reasons.
- [x] Ignore unrelated metadata fields for forward compatibility and classify unknown required capabilities as unsupported.
- [x] Add table-driven parser/classifier tests next to implementation in js/.
- [x] Document the boundary: no harness includes execution, module loader, async host, or actual imported upstream test files yet.

## Implemented files

- `js/test262_metadata.go` — frontmatter extraction and capability classification.
- `js/test262_metadata_test.go` — parser, missing/incomplete metadata, supported and unsupported requirement tests.
- `js/test262/README.md` — pinned upstream reference and integration boundary.

The parser intentionally handles the metadata subset required by this stage; it is not a general-purpose YAML implementation and ignores unrelated fields such as `esid`, `info`, and `author`.

## Metadata policy

- Missing frontmatter is a parse error for this metadata API.
- Malformed YAML is a parse error with context.
- Negative phase values are parsed as metadata only; this stage does not assert that runtime execution produces the expected error.
- Unknown feature/flag/include requirements are unsupported, never silently accepted.
- Classification is advisory and does not itself execute or pass a Test262 case.

## Constraints

- No new third-party dependency in this stage.
- Keep implementation and tests under js/.
- Do not claim official Test262 conformance based on metadata parsing or the local smoke suite.
