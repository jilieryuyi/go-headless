# Stage 983 — Resumable HTML5 parser session prototype

## Goal

Introduce a narrowly scoped copy of the pinned upstream HTML5 parser and expose a continuation boundary after a completed HTML script element. The existing navigation parser remains unchanged until the prototype is validated.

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

- This is an isolated parser prototype, not yet connected to Page navigation or JavaScript execution.
- `NextScript` currently yields every completed HTML script element; the caller must decide whether it is executable, parser-blocking, async, defer, module, or inert (for example, inside a template).
- No external script fetching, event-loop scheduling, document.write input insertion, or cancellation wrapper is added in this increment.
- The upstream parser source is copied rather than replacing the module dependency; the repository's existing use of `golang.org/x/net/html` remains intact.
- The copied source needs ongoing upstream security/bug-fix synchronization. Keep the documented tag and local diff current.

## Tests and validation

- Added a same-file test proving that the session yields at multiple completed script boundaries in document order, leaves following markup unconsumed at each pause, resumes the same document, and remains terminal after EOF.
- Compared the resumed final DOM serialization against one-shot parsing for a document containing foster-parented table text, implied table sections, adoption-agency formatting recovery, SVG foreign content, and post-script markup.
- Kept the malformed-formatting assertion aligned with the no-furthest-block adoption-agency path: the existing nested italic text remains under the bold element, and following text order is preserved.
- Exact-head CI run [50729886275](https://github.com/jilieryuyi/go-headless/actions/runs/50729886275) is queued. No test result is claimed until the platform jobs complete.

## Acceptance criteria

- [x] Pin and vendor the minimal upstream production source set.
- [x] Add a one-token parse continuation primitive without changing the existing Parse loop behavior.
- [x] Add an explicit parser session that yields after complete HTML script end-tag processing.
- [x] Add a regression test for partial DOM visibility and continuation.
- [ ] Run focused and full tests, vet, race, and CGO-disabled validation.
- [x] Compare resumed and one-shot tree output across foster parenting, implied table sections, formatting reconstruction, and foreign content.
- [ ] Extend pause/resume coverage to templates and script-in-template inertness.
- [ ] Integrate the session behind the existing Page HTML parser abstraction without changing default navigation until compatibility gates pass.
