# Stage 181 — CSS nth-child selector-list delimiter pairing

## Goal

Make `splitCSSNthOfArgument` recognize the `of` separator only at the top level of a correctly nested selector argument.

## Audit findings

- `splitCSSNthOfArgument` used independent parenthesis and square-bracket counters.
- Crossed closers could decrement a non-innermost counter, temporarily making the scanner believe it had returned to top level.
- This could allow the helper to identify `of` in malformed nested selector text. Downstream parsing may reject some such inputs, but the boundary scanner should enforce nesting itself.
- CSS strings in attribute selectors and escaped delimiter bytes must remain opaque to delimiter tracking.

## Plan

1. Replace the two independent counters with a typed delimiter stack.
2. Require `)` and `]` to match the innermost opener; reject unmatched/crossed closers.
3. Recognize `of` only when the stack is empty.
4. Preserve escape handling and quoted attribute values.
5. Add colocated direct helper tests for valid quoted delimiters and malformed crossed nesting.
6. Verify exact-head Go tests/vet and CSS Fuzz; CI is non-blocking.

## Progress

- [x] Audit nth argument splitter and identify crossed-closer counter desynchronization.
- [x] Convert to typed delimiter stack.
- [x] Reject mismatched and unmatched closing delimiters.
- [x] Add valid quoted-closer and malformed nesting regressions in root `css_test.go`.
- [ ] Verify exact-head Go tests/vet and CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Pending CI for test commit `c195538fa796b9bacb96a65a9ba043a6a82eecfe`.


## CI investigation and correction

The first CI run `50263982732` exposed a test-scope mismatch: `splitCSSNthOfArgument` deliberately returns the selector-list suffix after finding the top-level `of`; it does not validate that suffix. The initial malformed cases were placed after `of`, so those expectations were incorrect. The regressions now place crossed delimiters and an unterminated attribute string in the formula prefix, which this helper is responsible for scanning. Corrected tests were committed in `e9dfac010df7d3da5b744c1f142bc3d892610c28`.

- [x] Inspect Ubuntu/Windows failure logs and distinguish helper scope from downstream selector parsing.
- [x] Move malformed delimiter cases into the scanned formula prefix.
- [ ] Re-run Go tests/vet and bounded Fuzz on the corrected exact head; follow-up workflow result is not yet available.


The first follow-up Fuzz run `50264217317` also reported a compile error in the shared selector-tokenizer test fixture (invalid escaped Go raw-string delimiter), not a Fuzz-discovered parser crash. The source fixture was corrected in commit `9837e3d32d4b3baf2c650a185a25b2dcbebfb018`; rerun is pending.


## Latest shared verification snapshot

- Go run [50264342477](https://github.com/jilieryuyi/go-headless/actions/runs/50264342477): Ubuntu and Windows passed; macOS remains queued.
- CSS Fuzz run [50264342500](https://github.com/jilieryuyi/go-headless/actions/runs/50264342500) passed.
- The shared repository test suite includes both stages' regression tests. macOS is still outstanding, so these stages remain open.
