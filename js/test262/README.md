# Test262 integration notes

The engine's conformance work is tracked in the development records under `docs/development/`.

## Upstream reference

- Project: https://github.com/tc39/test262
- Pinned reference revision: `2d7b22ad527737bf5017469aacffb5fa7ba19c60`
- Revision date: 2026-12-18

This directory does not currently vendor upstream Test262 test files. The local smoke probes and metadata parser are project-authored. Do not describe them as official Test262 tests or as proof of Test262 compliance.

## Current support boundary

- `js/test262_metadata.go` extracts a deliberately limited subset of frontmatter: description, features, flags, includes, and negative phase/type.
- It preserves the JavaScript body as text and does not execute it.
- Frontmatter is decoded with the repository-pinned YAML v2 parser into typed fields. Only description, features, flags, includes, and negative phase/type are consumed; unrelated fields are ignored for forward compatibility.
- `classifyTest262` compares requirements against caller-supplied capability maps. An empty or missing capability entry is unsupported.
- Negative phases are metadata only. Expected parse/resolution/runtime errors are not yet executed or asserted.
- Includes are not loaded or evaluated by this stage.

Before importing upstream test files, preserve their source paths and copyright/license headers and review their associated Test262 license and harness requirements. Keep the upstream revision pin explicit when updating fixtures.

## Scheduling

`js/test262_scheduler.go` creates READY, SKIP, or UNSUPPORTED scheduling
records. READY means only that the declared requirements are present in the
caller-supplied capability maps; it is not a conformance pass. Explicit skips
must carry a reason. The scheduler never executes source and never assigns
PASS or FAIL. Those states are reserved for a future execution layer.
