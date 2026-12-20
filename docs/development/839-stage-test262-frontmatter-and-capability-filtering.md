# Stage 839 — Test262 frontmatter metadata and capability filtering

**Status: plan recorded; parser and classifier implementation in progress**

## Goal

Parse the YAML frontmatter used by official Test262 tests and classify tests before execution. Keep metadata interpretation separate from JavaScript execution so unsupported features, flags, includes, and negative phases are explicit rather than false passes.

## Work items

- [x] Confirm Test262 frontmatter delimiters and common metadata fields.
- [ ] Add typed metadata structures for description, flags, includes, features, and negative phase/type.
- [ ] Parse frontmatter without executing test source.
- [ ] Add a capability classifier with explicit supported feature/flag/include sets and stable skip reasons.
- [ ] Preserve unknown metadata and classify unknown required capabilities as unsupported.
- [ ] Add table-driven parser/classifier tests next to implementation in js/.
- [ ] Document the boundary: no harness includes execution, module loader, async host, or actual imported upstream test files yet.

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
