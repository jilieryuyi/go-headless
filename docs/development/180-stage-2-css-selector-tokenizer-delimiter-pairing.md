# Stage 180 — CSS selector tokenizer delimiter pairing

## Goal

Require correctly nested square-bracket attribute selectors and parenthesized functional selector arguments while preserving escaped delimiters, quoted attribute strings, comments, and top-level combinator splitting.

## Audit findings

- `tokenizeCSSSelector` used separate `bracketDepth` and `parenDepth` counters.
- Parentheses encountered while an attribute selector was open were ignored, so a crossed closer such as `)` could be silently accepted while `[` remained open.
- This loses delimiter order and differs from the typed-stack behavior already established in the CSS function and declaration scanners.
- CSS selector tokenization is the appropriate boundary to reject the malformed nesting before compound-selector normalization.

## Plan

1. Replace independent bracket/parenthesis counters with one typed delimiter stack.
2. Require each `]` or `)` to match the innermost opener; reject crossed and unmatched closers.
3. Keep quoted attribute-string contents opaque and preserve CSS escapes.
4. Split whitespace and combinators only when the stack is empty.
5. Add focused direct tokenizer tests in root `css_test.go`, including valid nested selectors, crossed delimiters, quoted closers, and escaped combinators.
6. Verify exact-head Go tests/vet and CSS Fuzz; queued CI does not block the next increment.

## Progress

- [x] Audit selector tokenizer and identify loss of delimiter order.
- [x] Replace depth counters with a typed delimiter stack.
- [x] Reject mismatched closing delimiters immediately.
- [x] Preserve quoted attribute values and escaped characters.
- [x] Add colocated direct tokenizer regression tests.
- [ ] Verify exact-head Go tests/vet and CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Pending exact-head CI for test commit `cd85b880ec2df820c3745e929e2ee7fbcc2ae691`.


## CI investigation and correction

The first CI run `50263832427` failed on both Ubuntu and Windows. The failure was a regression-fixture issue: the test used two backslashes before the combinator, which correctly represents an escaped backslash followed by a real `+` combinator, rather than a single escaped plus. The fixture was corrected in commit `ad084e0a8493d1b55a6d4d5b1edd6d46ecaa2519`. No product-code failure was reported by that test run.

- [x] Inspect failed Ubuntu/Windows logs and identify the incorrect test fixture.
- [x] Correct the escaped-plus fixture to use one CSS escape.
- [ ] Re-run Go tests/vet and bounded Fuzz on the corrected exact head; the follow-up workflow result has not yet appeared.


Follow-up CI on `ad084e0a` then found the corrected raw-string fixture had been emitted with an escaped Go delimiter, causing a compile error in the Fuzz job. The test source was rewritten with valid Go raw-string syntax and one CSS backslash in commit `9837e3d32d4b3baf2c650a185a25b2dcbebfb018`. Current Fuzz run `50264342500` is queued; Go rerun status is not yet visible.

- [x] Fix raw-string syntax in the escaped-combinator test.
- [ ] Confirm Go and Fuzz pass on the corrected exact head.


## Latest shared verification snapshot

- Go run [50264342477](https://github.com/jilieryuyi/go-headless/actions/runs/50264342477): Ubuntu and Windows passed; macOS remains queued.
- CSS Fuzz run [50264342500](https://github.com/jilieryuyi/go-headless/actions/runs/50264342500) passed.
- The shared repository test suite includes both stages' regression tests. macOS is still outstanding, so these stages remain open.
