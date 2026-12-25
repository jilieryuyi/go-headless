# Stage 505 — CSS namespace escaped-prefix and URL-function token boundaries

## Goal

Resolve the remaining namespace at-rule parser failures caused by hexadecimal escape terminators at token boundaries and malformed escaped URL-function test fixtures.

## Planned changes

- Stop namespace prefix scanning at a non-name delimiter immediately following a hex escape's consumed whitespace terminator.
- Preserve identifier continuation when a name character follows the escape.
- Use single-backslash CSS escapes in Go raw-string fixtures intended to represent CSS escapes.
- Distinguish a URL function token from a prefix followed by a whitespace-separated parenthesis.
- Keep namespace tests in root `css_test.go`, beside the implementation in `css.go`.
- Record exact-head Go/CSS Fuzz outcomes. CI failures do not block Stage 506.

## Progress

- [x] Reviewed Go CI [50437605068](https://github.com/jilieryuyi/go-headless/actions/runs/50437605068): namespace prefix and escaped URL-function tests remain among unrelated failures after Stage 504 parser changes.
- [x] Identified `@namespace -\\31 "urn:escaped-digit"` as a real scanner boundary defect: the escape consumes the separator whitespace, then the scanner incorrectly treats the following quote as part of the prefix.
- [x] Identified doubled backslashes in several raw-string fixtures for escaped URL function names; these represent escaped backslash characters, not the intended CSS hex escape.
- [x] Updated `consumeCSSNamespacePrefixToken` to stop after a consumed hex-escape terminator when the next character cannot continue the identifier.
- [x] Corrected escaped URL function raw-string fixtures to use one CSS backslash, including the leading-escape case.
- [x] Added whitespace-separated parenthesis negative cases so `url (` is not misread as a function token.
- [x] Go [50438230094](https://github.com/jilieryuyi/go-headless/actions/runs/50438230094) no longer reports the escaped prefix/URL-function token tests; the remaining failures are namespace selector integration and stylesheet isolation.
- [ ] Verify latest Go [50438402461](https://github.com/jilieryuyi/go-headless/actions/runs/50438402461) and CSS Fuzz [50438402412](https://github.com/jilieryuyi/go-headless/actions/runs/50438402412).

## Status

TARGETED NAMESPACE TOKEN REGRESSIONS PASS.
