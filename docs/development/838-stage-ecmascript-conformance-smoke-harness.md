# Stage 838 — ECMAScript conformance smoke harness and pinned Test262 baseline

**Status: initial curated smoke harness committed; execution pending**

## Goal

Create a repeatable, feature-labelled conformance smoke suite for the locally maintained `js/` engine. Establish an immutable upstream Test262 revision as the reference point, while clearly distinguishing locally authored smoke cases from imported official Test262 test files.

## Upstream reference

- Repository: https://github.com/tc39/test262
- Pinned revision: `2d7b22ad527737bf5017469aacffb5fa7ba19c60`
- Commit date: 2026-12-18
- This stage does not vendor the upstream suite or claim full Test262 compliance. The initial cases are locally authored probes aligned with selected ECMAScript features. Future imports must preserve upstream paths, metadata, license notices, and harness dependencies.

## Work items

- [x] Identify and pin an immutable Test262 upstream revision.
- [x] Add a table-driven conformance smoke runner using fresh Runtime instances per case.
- [x] Add feature-labelled probes for core language semantics and built-ins already expected to work.
- [x] Make failures report case ID and feature name independently.
- [x] Document exclusions: no full Test262 harness, includes, negative-phase metadata, module tests, or async host integration yet.
- [ ] Run focused and full JS tests; record unsupported features as findings rather than silently skipping them.

## Initial coverage

The initial table covers strict equality, lexical declarations, arrow functions, template literals, Array.prototype.map, Object.defineProperty, Symbol, and Promise.resolve/then checkpoint behavior. The suite reports both a stable local case ID and feature label. It intentionally does not imply that the upstream Test262 source files themselves have been imported.

## Constraints

- Keep the harness and tests inside `js/`, alongside the engine source.
- Do not import the entire upstream suite or add external dependencies in this stage.
- Do not mark unsupported features as passing or skip them without an explicit manifest status.
- Every test uses a fresh Runtime to avoid cross-case global state contamination.

## Acceptance

A deterministic, table-driven smoke suite executes a curated set of feature-labelled ECMAScript probes against fresh local Runtime instances. Documentation records the exact upstream reference revision and accurately states the limited scope.
