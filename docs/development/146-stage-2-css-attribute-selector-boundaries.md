# Stage 146 — CSS attribute-selector boundary audit

## Goal

Audit and harden the supported CSS attribute-selector parser boundaries used by ordinary selectors and `:has()` relative selectors. Preserve the current explicitly partial compatibility scope.

## Planned work

- [x] Inspect attribute-selector tokenization and matching implementation before changing behavior.
- [x] Add root `css_test.go` table-driven coverage for empty quoted/unquoted values and each supported attribute operator.
- [x] Cover case-sensitivity flags and invalid/duplicate/trailing flag tokens; assert the documented supported behavior rather than assuming unsupported syntax.
- [x] Cover escaped closing brackets, escaped quotes, and delimiter-looking bytes inside quoted values.
- [ ] Cover malformed/unclosed brackets and invalid operator/value combinations; verify invalid selectors are rejected without panic.
- [ ] Extend the existing CSS selector Fuzz seed corpus for newly identified edge cases.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`; verify exact-head cross-platform CI and bounded Fuzz before marking complete.

## Implementation constraints

- Keep all CSS selector and `:has()` tests in the root `css_test.go` beside the root CSS implementation.
- Do not change production parsing unless a regression test demonstrates a concrete defect.
- Do not broaden the public compatibility claim beyond the cases actually implemented and tested.

## Implementation

The source audit confirmed that the current parser supports presence, exact, whitespace-token, language-prefix, prefix, suffix, and substring operators; optional `i`/`s` flags; quoted strings and CSS escapes. Empty values are accepted for equality but intentionally do not match `^=`, `$=`, or `*=`. Unsupported/malformed suffixes are rejected.

Added colocated table-driven coverage to root `css_test.go` for all of the above, including malformed operators/flags, escaped attribute-name delimiters, escaped quotes, and comment-like text inside quoted values. No production code changed: the audit and regression cases did not yet demonstrate a production defect.

## Verification

- Push commit: `277e19c94d96e1aac6e4ebb3b2a6f59f24004065`.
- Go CI run [50245086413](https://github.com/jilieryuyi/go-headless/actions/runs/50245086413): queued at record time.
- Bounded CSS relative-selector Fuzz run [50245086501](https://github.com/jilieryuyi/go-headless/actions/runs/50245086501): queued at record time.
- Local test/vet commands are not available through the repository connector; do not mark verification complete until Actions reports the result.

## Progress

<badge color="warning">IMPLEMENTED — VERIFICATION PENDING</badge> Parser audit and colocated regression tests are committed. CI and Fuzz remain pending.
