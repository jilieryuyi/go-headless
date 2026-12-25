# Stage 183 — CSS attribute selector string boundaries

## Goal

Keep attribute-selector boundary scanning consistent with CSS bad-string tokenization: an unescaped newline inside a quoted attribute value must terminate the scan as invalid, while an escaped newline remains part of the string.

## Audit findings

- `findCSSAttributeSelectorEnd` already handled quotes and complete CSS escapes, but it continued scanning after an unescaped LF, CR, or form-feed inside a quoted string.
- A later quote and closing square bracket could therefore be mistaken for the end of the malformed attribute selector.
- The downstream attribute parser also validates quoted values, but the boundary helper should reject the malformed string itself rather than return a misleading selector boundary.

## Plan

1. Reject unescaped LF, CR, and form-feed while inside a quoted attribute value.
2. Keep the existing escape-consumption path before string newline validation so escaped line continuations remain valid.
3. Add direct helper tests for all three unescaped newline forms and escaped LF.
4. Verify exact-head Go tests/vet and CSS Fuzz; CI does not block further work.

## Progress

- [x] Audit attribute selector end scanner and confirm unescaped string newline acceptance.
- [x] Reject LF, CR, and form-feed in quoted attribute strings.
- [x] Preserve escaped newline handling through `consumeCSSEscape`.
- [x] Add colocated direct helper regressions in root `css_test.go`.
- [ ] Verify exact-head Go tests/vet and CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Go run [50264898370](https://github.com/jilieryuyi/go-headless/actions/runs/50264898370) is queued. CSS Fuzz run [50264898511](https://github.com/jilieryuyi/go-headless/actions/runs/50264898511) is in progress. No pass is claimed yet.


## Exact test-head verification

- Go run [50264919694](https://github.com/jilieryuyi/go-headless/actions/runs/50264919694): Ubuntu and Windows passed; macOS remains queued.
- CSS Fuzz run [50264919675](https://github.com/jilieryuyi/go-headless/actions/runs/50264919675) remains in progress.
- Stage remains IN PROGRESS pending macOS and Fuzz.
