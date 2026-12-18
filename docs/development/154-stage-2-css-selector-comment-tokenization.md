# Stage 154 — CSS selector comment tokenization boundaries

## Goal

Ensure CSS comments are removed as comments, not converted into whitespace. Only authored whitespace may create a descendant combinator. Preserve quoted comment-like text and recover from an unterminated trailing comment.

## Planned work

- [x] Remove comments without synthesizing whitespace between adjacent selector tokens.
- [x] Preserve explicit whitespace around comments as descendant combinator whitespace.
- [x] Cover comments inside compound selectors, around combinators, and inside forgiving/strict functional selector lists.
- [x] Preserve comment-like text inside quoted attribute values.
- [x] Verify unterminated trailing comments consume the remainder while preserving a valid selector prefix.
- [x] Keep all selector regressions colocated in root `css_test.go`.
- [x] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Progress

- [x] Added regression coverage in root `css_test.go`; exact-head CI exposed that the comment stripper inserted a space and broke compound selectors.
- [x] Fix `stripCSSComments` to remove comments without writing a synthetic space; preserve whitespace already present in the source.
- [x] Validate the corrected implementation with full tests/vet on all supported CI platforms and bounded CSS Fuzz.

## Validation

Initial CI failure: Go run [50251734146](https://github.com/jilieryuyi/go-headless/actions/runs/50251734146), Ubuntu test output identified the selector-comment regression. The fix is committed as `76196790c64ec6f66e98e921c576e63cb9b59cf7`. Exact-head validation is queued in Go run [50251870990](https://github.com/jilieryuyi/go-headless/actions/runs/50251870990) and CSS fuzz run [50251871071](https://github.com/jilieryuyi/go-headless/actions/runs/50251871071).


## Consolidated selector-tokenizer coverage

The selector-tokenizer portion was first explored in the earlier Stage 153 workstream and is consolidated here so Stage 153 remains dedicated to the custom-property dependency-graph audit.

Root `css_test.go` includes `TestCSSSelectorCommentsAreRemovedWithoutCreatingWhitespace`, covering:

- Comments between type/class tokens and adjacent to child combinators.
- Comments adjacent to actual whitespace, preserving descendant combinators only when whitespace is present.
- Comments inside nested `:is()` and `:not()` arguments, including delimiter-like characters inside the comment.
- Literal `/* ... */` text inside quoted attribute values.
- Unterminated trailing comments consuming the remainder while preserving the valid selector prefix.

Selector tokenization fix: `77bea47bc741b189dd0c5cce25df88506b4de5cc`. Stylesheet comment stripping also no longer inserts synthetic whitespace: `76196790c64ec6f66e98e921c576e63cb9b59cf7`.

Exact-head Fuzz [50251871071](https://github.com/jilieryuyi/go-headless/actions/runs/50251871071) passed both bounded CSS relative-selector Fuzz and custom-property cycle-graph Fuzz. Exact-head cross-platform Go tests/vet [50251870990](https://github.com/jilieryuyi/go-headless/actions/runs/50251870990): Ubuntu and Windows passed; macOS is still queued.


## Closure

- [x] Removed the synthetic whitespace insertion from `stripCSSComments` in commit `76196790c64ec6f66e98e921c576e63cb9b59cf7`.
- [x] Full tests and `go vet` passed with `CGO_ENABLED=0` on Ubuntu, macOS, and Windows in [run 50251909203](https://github.com/jilieryuyi/go-headless/actions/runs/50251909203).
- [x] Corrected Fuzz workflow verified the selector Fuzz target (481,800 executions / 30 seconds) and comment-removal Fuzz target (437,756 executions / 30 seconds): [run 50252478316](https://github.com/jilieryuyi/go-headless/actions/runs/50252478316).


## Stage 155 Fuzz workflow reliability correction

The earlier [50251871071](https://github.com/jilieryuyi/go-headless/actions/runs/50251871071) workflow was misconfigured and did not actually run its named Fuzz targets; it should not be treated as Fuzz validation. Stage 155 corrected the shell quoting, added a comment-removal target, and now verifies execution counts. A valid three-target rerun is [50252602136](https://github.com/jilieryuyi/go-headless/actions/runs/50252602136), currently in progress.
