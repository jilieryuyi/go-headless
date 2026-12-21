# Stage 982 — Upstream HTML5 parser resumability seam audit

## Goal

Choose a maintainable route to pause and resume HTML5 tree construction at parser-blocking script boundaries without replacing the WHATWG tree-construction algorithm with a simplified tokenizer-driven DOM builder.

## Upstream audit

The repository currently depends on `golang.org/x/net/html v0.38.0`.

The upstream implementation has the required state, but does not expose it as an extension point:

- The `parser` type is unexported.
- The tokenizer, current token, open-elements stack (`oe`), active-formatting-elements stack (`afe`), head/form pointers, template insertion-mode stack, current/original insertion modes, foster-parenting flag, quirks flag, fragment/context state, and document root are private parser fields.
- `parseCurrentToken` and `parse` are unexported.
- `Parse` constructs a parser internally, runs it through EOF, and returns only the completed document.
- `Tokenizer` is public, but driving it independently does not provide access to the tree builder's insertion modes, stacks, foster-parenting behavior, or parser reprocessing state.

Consequently, wrapping `html.Parse`, using `ParseFragment`, or pausing a separate `Tokenizer` cannot preserve a live Tree Builder state across script execution.

## Architecture decision

Do not build a second HTML tree-construction algorithm in this repository.

The practical implementation route is a narrowly scoped, pinned local fork of the upstream `x/net/html` parser, preserving upstream tree construction and exposing a small incremental driver API. Keep the public behavior of existing `Parse`/navigation unchanged until the incremental path passes the compatibility suite.

The fork should add only the minimum surface needed by the page pipeline:

1. A parser session that owns the existing tokenizer and complete upstream parser state for its lifetime.
2. A bounded `Step`/continuation operation that advances normal tokenization and tree construction until EOF, error, or a completed parser-inserted classic script is ready for execution.
3. A pause result that references the script element already inserted into the shared document tree; the caller executes it synchronously and then resumes the same parser session.
4. Explicit cancellation/error propagation and terminal-state rules.
5. No exported mutable access to internal stacks or insertion-mode fields.

The exact pause hook must be placed after the script element's text and closing token have been processed by the upstream text insertion mode, but before the next input token is consumed. The implementation must account for token reprocessing and parser state transitions; checking only a token name outside the tree builder is insufficient.

## Alternatives considered

- **Tokenizer wrapper:** rejected. It cannot observe or preserve Tree Builder insertion modes and stacks.
- **Whole-document `html.Parse` plus post-parse script walk:** retained as the current compatibility fallback, but it cannot provide parser-blocking execution timing.
- **Fragment parsing around each script:** rejected as a primary architecture. It creates independent parsing contexts and cannot faithfully resume the original document's formatting/table/template state.
- **Full independent HTML5 parser rewrite:** rejected due to unnecessary standards and maintenance risk.
- **Narrow upstream fork:** selected for a prototype, subject to measuring copied source size, module impact, and ongoing upstream synchronization cost before making it the default.

## Acceptance criteria for the next implementation stage

- [ ] Pin the exact upstream source revision and document the fork delta.
- [ ] Keep upstream HTML5 tree-construction routines intact except for a narrow pause/continuation seam.
- [ ] Prove pause occurs after the script node is complete and before following markup is consumed.
- [ ] Prove resume uses the same open-elements stack, active-formatting stack, template insertion modes, and insertion mode.
- [ ] Cover table foster parenting, implied `tbody`, adoption-agency formatting recovery, raw-text scripts, malformed nesting, and foreign-content boundaries across pause/resume.
- [ ] Keep the current whole-document parser as a fallback until all compatibility and navigation tests pass.
- [ ] Run focused/full tests, vet, race, CGO-disabled checks, and exact-head Linux/macOS/Windows CI.

## Validation status

This stage is an upstream source audit and architecture decision, not an implementation of parser pause/resume. Existing Stage 981 characterization tests remain the initial compatibility baseline. CI is still pending; no test result is inferred from queued workflow runs.

## Fork footprint measurement

At the pinned v0.38.0 tag, the production source needed by the `html` and `html/atom` packages is approximately 275 KiB (281 KB) across 13 Go source files (excluding tests, testdata, charset helpers, and generators). The largest pieces are the entity table, parser/tree-construction implementation, tokenizer, and atom table.

This is a meaningful but bounded maintenance cost. It is substantially safer than reimplementing HTML5 tree construction, but the prototype must keep the fork delta small, preserve upstream license headers, record the exact upstream tag/commit, and include an explicit upstream-sync procedure. Before introducing a module-level `replace`, verify that no other transitive dependency requires unrelated `golang.org/x/net` packages from the same module.

The next stage should begin with a minimal fork and parser-session API behind the existing `HTMLDocumentParser` boundary. It must not switch navigation to the incremental parser until pause/resume semantics are covered by the compatibility suite.
