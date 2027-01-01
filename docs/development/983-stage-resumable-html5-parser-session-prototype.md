# Stage 983 — Resumable HTML5 parser session prototype

## Goal

Introduce a narrowly scoped copy of the pinned upstream HTML5 parser and expose a continuation boundary after a completed HTML script element. The repository's document, CSS, layout, JavaScript, and navigation code now share the local fork's Node types. Navigation still uses the fork's whole-document `Parse` entry point; the incremental `ParserSession` is not yet connected to script execution.

## Upstream source pin

- Module: `golang.org/x/net`
- Version: `v0.38.0`
- Tag commit: `e1fcd82abba34df74614020343be8eb1fe85f0d9`
- Local package: `internal/html5`
- Production source copied: 13 Go files across `internal/html5` and `internal/html5/atom`, approximately 281 KB (275 KiB) as committed, including package docs.
- Original Go Authors BSD license headers are preserved in copied source files, and the upstream BSD license text is included at `internal/html5/LICENSE`.
- Atom imports are rewritten to the repository-local `internal/html5/atom` package.
- The upstream `parse.go` delta is intentionally narrow: extract one-token advancement into `parseNext`, retain the original parse loop on top of it, track a completed HTML script in text insertion mode, and expose `ParserSession`.

## API prototype

`NewParserSession(reader)` creates a parser session. `NextScript()` advances the same tokenizer and upstream Tree Builder until a complete HTML script element is consumed, or EOF/error is reached. The caller can inspect/mutate the live partial document through `Document()`, execute the returned script synchronously, and call `NextScript()` again.

The pause marker is set only in upstream text insertion mode when the current open element is an HTML-namespace script and its end tag is consumed. It is not inferred from a standalone tokenizer stream. The parser object, open-elements stack, active-formatting stack, insertion mode, template stack, and tokenizer remain owned by the same session between calls.

## Scope and limitations

- The fork's Node and whole-document Parse implementation now back the existing Page/Document pipeline.
- The incremental `ParserSession` remains a prototype and is not yet connected to Page navigation or JavaScript execution.
- `NextScript` currently yields every completed HTML script element; the caller must decide whether it is executable, parser-blocking, async, defer, module, or inert (for example, inside a template).
- No external script fetching, event-loop scheduling, document.write input insertion, or cancellation wrapper is added in this increment.
- Root-package HTML/DOM references have been migrated to `internal/html5`; the `golang.org/x/net` module requirement remains in `go.mod` pending a dependency-usage/tidy audit.
- The copied source needs ongoing upstream security/bug-fix synchronization. Keep the documented tag and local diff current.

## Tests and validation

- Added a same-file test proving that the session yields at multiple completed script boundaries in document order, leaves following markup unconsumed at each pause, resumes the same document, and remains terminal after EOF.
- Compared the resumed final DOM serialization against one-shot parsing for a document containing foster-parented table text, implied table sections, adoption-agency formatting recovery, SVG foreign content, and post-script markup.
- Verified that a template-contained HTML script is yielded for caller-side inertness classification, while an SVG-namespace script does not create an HTML parser pause.
- Kept the malformed-formatting assertion aligned with the no-furthest-block adoption-agency path: the original italic node remains under the bold element for `two`, then the active formatting element is reconstructed as a sibling for `three`.
- The source migration and session regression commits have exact-head Actions runs queued; see [the latest workflow runs](https://github.com/jilieryuyi/go-headless/actions). No test result is claimed until the platform jobs complete.

## Acceptance criteria

- [x] Pin and vendor the minimal upstream production source set.
- [x] Add a one-token parse continuation primitive without changing the existing Parse loop behavior.
- [x] Add an explicit parser session that yields after complete HTML script end-tag processing.
- [x] Add a regression test for partial DOM visibility and continuation.
- [ ] Run focused and full tests, vet, race, and CGO-disabled validation.
- [x] Compare resumed and one-shot tree output across foster parenting, implied table sections, formatting reconstruction, and foreign content.
- [x] Verify template-contained scripts are surfaced for caller-side inertness classification and foreign SVG scripts do not pause HTML tree construction.
- [ ] Add caller-side template-inertness filtering before navigation script execution.
- [x] Migrate existing root-package DOM and HTML parser references to the local fork while retaining whole-document parsing as the navigation default.
- [ ] Integrate the incremental session behind the Page HTML parser abstraction without changing default navigation until compatibility gates pass.
