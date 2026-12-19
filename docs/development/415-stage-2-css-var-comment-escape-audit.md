# Stage 415 — CSS var() comment-removal and escape regression audit

## Goal

Harden the new comment-removal path with tests proving that comment-like text inside strings and escaped characters is preserved, while genuine comments are removed. Correct the escaped-identifier fixture added in Stage 414 so it exercises one CSS hexadecimal escape rather than a doubled backslash.

## Planned changes

- Correct Stage 414's raw-string fixture to use a single CSS escape introducer.
- Test comment-like text inside quoted fallback strings remains literal and does not become a dependency.
- Test escaped slash sequences are not mistaken for comment openers.
- Test genuine comments around nested fallback functions are removed without changing dependency extraction.
- Keep tests in root `css_test.go`; modify implementation only if a regression exposes a defect.

## Progress

- [x] Audit found Stage 414's escaped-name fixture contained two literal backslashes, so it did not accurately test a CSS hex escape.
- [x] Correct Stage 414 raw-string fixture from a doubled backslash to a single CSS hex escape introducer (`727ccf8`).
- [x] Add `TestCSSVarCommentRemovalPreservesStringsAndEscapedCommentMarkers` in root `css_test.go` (`727ccf8`), checking comment-like text and nested `var()` inside quoted fallback strings, dependency extraction, and escaped comment delimiters.
- [x] No implementation defect found in the comment remover; no `css.go` change required.
- [ ] Go CI [50421347862](https://github.com/jilieryuyi/go-headless/actions/runs/50421347862) and CSS fuzz [50421347911](https://github.com/jilieryuyi/go-headless/actions/runs/50421347911) are queued for commit `727ccf8`. Local Go tests/vet have not been run. CI does not block Stage 416.

## Status

IMPLEMENTED; VALIDATION PENDING.
