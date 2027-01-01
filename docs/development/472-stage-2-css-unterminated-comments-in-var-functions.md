# Stage 472 — Unterminated comments invalidate var() without leaking delimiters

## Goal

Verify that an unterminated CSS comment inside a var() function consumes the remainder of the value, does not expose delimiter-looking bytes as syntax, does not create dependency edges, and makes the affected declaration invalid. Confirm unrelated valid custom properties remain usable.

## Planned changes

- Audit `skipCSSComment`, `findCSSFunctionEnd`, `cssCustomPropertyReferences`, and runtime substitution for unterminated-comment handling.
- Add direct scanner coverage proving an unterminated comment prevents a later ')' from closing the function.
- Add a computed-style regression where an unterminated comment occurs inside a local custom-property var() value; verify inherited value restoration and a dependent use-site fallback.
- Add an independent valid reference and a quoted comment-looking string as controls.
- Keep tests in root `css_test.go`; modify implementation only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 473.

## Progress

- [x] Audit `skipCSSComment`: an unterminated comment consumes the remainder of the input; `findCSSFunctionEnd` now skips it to EOF, dependency extraction therefore creates no partial edges, and runtime substitution treats the unclosed function as invalid.
- [x] Add `TestCSSUnterminatedCommentsDoNotCloseVarFunctionsOrCreateEdges` in root `css_test.go`, covering direct scanning, empty dependency edges, use-site fallback recovery, dependent fallback recovery, independent valid references, and a quoted comment-looking string.
- [x] No additional implementation change required after Stage 471; the new regression is consistent with EOF comment consumption.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `3cf45bf19c982561781fea58c579f848cf5387f9` checked; workflow runs: CSS has relative-selector fuzz queued [50429152087](https://github.com/jilieryuyi/go-headless/actions/runs/50429152087); Go queued [50429152202](https://github.com/jilieryuyi/go-headless/actions/runs/50429152202).

## Status

IMPLEMENTED; VALIDATION PENDING.
